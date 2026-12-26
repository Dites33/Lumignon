# Security

**Please do not report a security problem in a public issue.**

1. Open the [private report form](https://github.com/Dites33/Lumignon/security/advisories/new) (Security tab, then "Report a vulnerability"). You need a GitHub account.
2. Only you and the maintainer can read the report.
3. Say which version you use (Settings > About), what you did, what happened, and what an attacker could do with it.

Please leave out passwords, API keys, your public IP address and your `config.json` file. Give the maintainer time to publish a fix before you talk about the problem in public.

This is a hobby project: there is no guaranteed response time and no reward. If the form is not available, open an issue that only asks for a private contact, without any detail.

**Supported version**: only the [latest release](https://github.com/Dites33/Lumignon/releases/latest) gets fixes.

**Already known**: apart from the IKEA Dirigera, the supported lights do not encrypt the local network traffic Lumignon uses, the phone page uses HTTP, and the `.exe` is not signed. See the [README](README.md#security).
