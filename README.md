# Aiven Audit (Go) 📝🕵️

Fetches project event logs from the Aiven API (`POST /v1/organization/{organization_id}/project/{project_id}/event-logs`), and logs them to standard out.

## Configuration

| environment variable  | description                          |
|-----------------------|--------------------------------------|
| AIVEN_AUDIT_PAT       | Access token for Aiven API           |
| AIVEN_ORGANIZATION_ID | ID of the Aiven organization         |
| AIVEN_PROJECT_NAME    | Name of the Aiven project to audit   |

The access token needs the `project:event_logs:read` permission on the project.

## Verifying the aiven-audit images and their contents

The images are signed "keylessly" using [Sigstore cosign](https://github.com/sigstore/cosign).
To verify their authenticity run
```
cosign verify \
--certificate-identity "https://github.com/nais/aiven-audit/.github/workflows/main.yml@refs/heads/main" \
--certificate-oidc-issuer "https://token.actions.githubusercontent.com" \
europe-north1-docker.pkg.dev/nais-io/nais/images/aiven-audit@sha256:<shasum>
```

The images are also attested with SBOMs in the [CycloneDX](https://cyclonedx.org/) format.
You can verify these by running
```
cosign verify-attestation --type cyclonedx  \
--certificate-identity "https://github.com/nais/aiven-audit/.github/workflows/main.yml@refs/heads/main" \
--certificate-oidc-issuer "https://token.actions.githubusercontent.com" \
europe-north1-docker.pkg.dev/nais-io/nais/images/aiven-audit@sha256:<shasum>
```
