# Security Policy

## Reporting a Vulnerability

Please report security vulnerabilities through GitHub Security Advisories:
https://github.com/logos-project/logos/security/advisories/new

Do NOT file a public issue for security vulnerabilities.

## Response Timeline

- **Acknowledgment**: Within 48 hours
- **Assessment**: Within 1 week
- **Fix/Disclosure**: Within 90 days

## Supported Versions

| Version | Supported |
|---------|-----------|
| 0.1.x   | Yes       |

## Security Measures

- FIPS 140-2 compatible cryptography (BoringCrypto build tag)
- Tamper-evident audit logging (SHA-256 hash chains)
- RBAC with principle of least privilege
- TLS 1.3 enforcement for PHI data
- Regular dependency scanning (govulncheck, Trivy)
- SBOM generation for supply chain transparency
