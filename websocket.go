package main

// WebSocket, côté client, réduit à ce que la Dirigera demande : lire des messages texte et répondre aux « ping » (RFC 6455).

import (
	"bufio"
	"crypto/rand"
	"crypto/sha1"
	"crypto/tls"
	"encoding/base64"
	"encoding/binary"
	"io"
	"net"
	"net/http"
	"sync"
	"time"
)

const messageMax = 1 << 20

var errSocket = net.ErrClosed

type socket struct {
	c net.Conn
	r *bufio.Reader
	m sync.Mutex // une trame écrite à la fois
}

func ouvrirSocket(hote, chemin, jeton string, t *tls.Config) (*socket, error) {
	c, err := tls.DialWithDialer(&net.Dialer{Timeout: 4 * time.Second}, "tcp", hote, t)
	if err != nil {
		return nil, err
	}
	c.SetDeadline(time.Now().Add(6 * time.Second))
	alea := make([]byte, 16)
	rand.Read(alea)
	cle := base64.StdEncoding.EncodeToString(alea)
	req, err := http.NewRequest("GET", "https://"+hote+chemin, nil)
	if err != nil {
		c.Close()
		return nil, err
	}
	for k, v := range map[string]string{"Upgrade": "websocket", "Connection": "Upgrade", "Sec-WebSocket-Version": "13", "Sec-WebSocket-Key": cle, "Authorization": "Bearer " + jeton} {
		req.Header.Set(k, v)
	}
	s := &socket{c: c, r: bufio.NewReader(c)}
	h := sha1.Sum([]byte(cle + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
	if err = req.Write(c); err == nil {
		var res *http.Response
		if res, err = http.ReadResponse(s.r, req); err == nil && (res.StatusCode != 101 || res.Header.Get("Sec-WebSocket-Accept") != base64.StdEncoding.EncodeToString(h[:])) {
			err = errSocket
		}
	}
	if err != nil {
		c.Close()
		return nil, err
	}
	c.SetDeadline(time.Time{})
	return s, nil
}

// ecrire envoie une trame, masquée comme la norme le demande à un client.
func (s *socket) ecrire(op byte, b []byte) error {
	if len(b) > 125 {
		return errSocket // Lumignon n'envoie que des trames de service
	}
	masque := make([]byte, 4)
	rand.Read(masque)
	t := append([]byte{0x80 | op, 0x80 | byte(len(b))}, masque...)
	for i, v := range b {
		t = append(t, v^masque[i%4])
	}
	s.m.Lock()
	defer s.m.Unlock()
	s.c.SetWriteDeadline(time.Now().Add(5 * time.Second))
	_, err := s.c.Write(t)
	return err
}

// lire attend le message suivant, delai au plus sans rien recevoir.
func (s *socket) lire(delai time.Duration) ([]byte, error) {
	var message []byte
	for {
		s.c.SetReadDeadline(time.Now().Add(delai))
		var e [2]byte
		if _, err := io.ReadFull(s.r, e[:]); err != nil {
			return nil, err
		}
		n := uint64(e[1] & 0x7f)
		if e[1]&0x80 != 0 { // un serveur ne masque jamais
			return nil, errSocket
		}
		if n == 126 {
			var x [2]byte
			if _, err := io.ReadFull(s.r, x[:]); err != nil {
				return nil, err
			}
			n = uint64(binary.BigEndian.Uint16(x[:]))
		} else if n == 127 {
			var x [8]byte
			if _, err := io.ReadFull(s.r, x[:]); err != nil {
				return nil, err
			}
			n = binary.BigEndian.Uint64(x[:])
		}
		op := e[0] & 0x0f
		if n > messageMax || uint64(len(message))+n > messageMax || op >= 8 && n > 125 {
			return nil, errSocket
		}
		b := make([]byte, n)
		if _, err := io.ReadFull(s.r, b); err != nil {
			return nil, err
		}
		switch op {
		case 0, 1, 2:
			message = append(message, b...)
			if e[0]&0x80 != 0 {
				return message, nil
			}
		case 8:
			return nil, errSocket
		case 9:
			if err := s.ecrire(10, b); err != nil {
				return nil, err
			}
		}
	}
}
