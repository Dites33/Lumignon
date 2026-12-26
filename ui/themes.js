'use strict';
// Un thème = neuf couleurs pour le sombre, neuf pour le clair.
const COULEURS = [
  ['fond', 'Fond'], ['rail', 'Barre latérale'], ['panneau', 'Panneau'], ['carte', 'Cartes'], ['bord', 'Bordures'],
  ['texte', 'Texte'], ['doux', 'Texte secondaire'], ['accent', 'Accent'], ['accent2', 'Second accent'],
];
const T = (id, nom, s, c) => {
  const o = l => Object.fromEntries(COULEURS.map(([k], i) => [k, '#' + l.split(' ')[i]]));
  return {id, nom, sombre: o(s), clair: o(c)};
};
const THEMES = [
  T('fete', 'Nuit de fête', '1d283c 151c2a 1a2334 22304a 33466b f2f5fc 9cadd0 ff8a7d ffd180', 'f4f6fb e3e9f5 ebeff8 ffffff c9d3e8 1b2740 55658a c2382b a86400'),
  T('ardoise', 'Ardoise', '2b2f38 1f2226 23272e 363d4b 454e60 eef1f6 a3afc6 b98bff 8f7bff', 'f3f4f7 dfe3ea e9ecf1 ffffff c8cfdb 22262e 586275 7434d6 5a45d6'),
  T('sapin', 'Sapin', '14261f 0d1a15 112019 1b332a 2c5042 edf6f0 96b8a8 f0c667 7fd6a2', 'f2f7f3 dbe9df e6f0e9 ffffff bfd6c7 14291f 4b6a5b 946200 1d7a48'),
  T('canneberge', 'Canneberge', '2a1620 1d0e16 24121b 391f2c 59334a fbf0f4 cfa3b6 ff7ba0 ffc48c', 'fcf4f6 f1dde4 f7e8ed ffffff e2c2ce 34131f 7d5463 bb2355 a45a12'),
  T('givre', 'Givre', '12222e 0b1720 0f1c27 193040 2a4c62 eaf6fc 93b4c7 6fd0f5 b6f0e2', 'f0f7fb d8e8f1 e4f0f6 ffffff b9d3e1 10273a 48677b 0b6f9e 0f7a66'),
  T('braise', 'Braise', '121214 0b0b0d 0f0f11 1b1c1f 303238 f0f0f2 a0a4ad f5a524 ff7a45', 'f7f6f4 e8e5df f0eee9 ffffff d5d0c6 201d18 6a6459 9a5c00 b7410e'),
];
const tousThemes = () => [...THEMES, ...(E ? E.reglages.apparence.themes || [] : [])];
const themeParId = id => tousThemes().find(t => t.id === id) || THEMES[0];
const systemeSombre = matchMedia('(prefers-color-scheme: dark)');
const estSombre = m => m === 'sombre' || (m !== 'clair' && systemeSombre.matches);

function clarte(hex) {
  const [r, g, b] = [1, 3, 5].map(i => parseInt(hex.slice(i, i + 2), 16) / 255).map(v => v <= .04045 ? v / 12.92 : ((v + .055) / 1.055) ** 2.4);
  return .2126 * r + .7152 * g + .0722 * b;
}
function contraste(a, b) { const [x, y] = [clarte(a), clarte(b)].sort((p, q) => q - p); return (x + .05) / (y + .05); }

function appliquerTheme(ap) {
  const t = themeParId(ap.theme), sombre = estSombre(ap.mode), c = sombre ? t.sombre : t.clair, s = document.documentElement.style;
  for (const [k] of COULEURS) s.setProperty('--' + k, c[k]);
  s.setProperty('--encre', contraste(c.accent, '#10131a') > contraste(c.accent, '#ffffff') ? '#10131a' : '#ffffff');
  s.setProperty('--alerte', sombre ? '#ff8a8e' : '#c42b31'); s.setProperty('--ok', sombre ? '#3fbf83' : '#1c7f50');
  document.documentElement.style.colorScheme = sombre ? 'dark' : 'light';
  document.documentElement.dataset.sombre = sombre ? '1' : '';
  if (window.titreSombre) window.titreSombre(sombre);
  try { localStorage.setItem('theme', JSON.stringify([c, sombre])); } catch {}
}
systemeSombre.addEventListener('change', () => E && appliquerTheme(E.reglages.apparence));
