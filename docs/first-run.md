# First administrator

RSSparrow checks the database each time the API starts. On a fresh installation, open the primary reader address in a browser to create the first administrator. Recreating the API container preserves the accounts and setup state in PostgreSQL.

## Keep the two secrets separate

The setup code authorizes creation of the first administrator. Enter it only in the setup form on your own instance. After the first administrator exists, setup closes. Public registration is a separate setting and starts disabled.

The application encryption key protects stored credentials. Never enter it in the setup form. New v0.3.1 installations generate a single line of 44 Base64 characters. Back up this key and the database together. See [key formats and upgrades](file-layout.md#application-encryption-key).

## Choose one installation

Run the commands from the project root. Each stack has its own Compose project and storage. All three default to [http://127.0.0.1:8080](http://127.0.0.1:8080/). Keep the database and its matching credentials together. Never remove the data volume to trigger setup.

### Standard source stack

```sh
sh scripts/init-secrets.sh
docker compose up --build -d --wait
```

The script creates missing files in the private `secrets/` directory and preserves existing credentials. If an earlier source checkout lacks `secrets/setup_code`, run the script before starting the new stack. Only the API mounts this code, at `/run/secrets/setup_code`.

If prompted, retrieve the code in a private terminal on the Docker host.

```sh
cat ./secrets/setup_code
```

### Standalone source stack with generated volumes

```sh
docker compose -f compose.first-run.yaml up --build -d --wait
```

The `initialize` service creates the credentials automatically. Retrieve the code from the `api-auth` volume if prompted.

```sh
docker compose -f compose.first-run.yaml run --rm --no-deps --entrypoint cat initialize /run/initial/setup_code
```

### Registry quickstart

The [registry template](../deploy/quickstart/compose.yaml) requires a published image. Initialize the volumes before starting the services.

```sh
docker compose -f deploy/quickstart/compose.yaml run --rm init
docker compose -f deploy/quickstart/compose.yaml up -d --wait
```

Retrieve the code from the `api-auth` volume if prompted.

```sh
docker compose -f deploy/quickstart/compose.yaml run --rm --no-deps --entrypoint cat init /run/initial/setup_code
```

## Complete local setup

1. Use the exact primary `RSSPARROW_ORIGIN`. The two-step form asks for a display name, an unused login and, when needed, the setup code. Choose and confirm a password of 15–256 Unicode characters.
2. Creating the first `Admin` permanently closes local setup. Ordinary public registration starts disabled. If an administrator later enables it, new public registrations create `User` accounts.

The only code-free browser configuration uses a bind address of `127.0.0.1` and an HTTP origin of `127.0.0.1` or `localhost` with an explicit port. Compose passes the actual bind setting to the API. A different bind address or an HTTPS origin requires the code. For a reverse proxy, set `RSSPARROW_ORIGIN` to the exact public HTTPS origin before startup. Keep the code out of URLs, logs, screenshots and source control. A missing or invalid required code blocks setup.

## Managed sign-in with OpenID Connect

The [OIDC overlay](../compose.oidc.yaml) adds an identity provider. An OIDC-only deployment also disables local login, public signup and invitations and seals local setup. With provisioning enabled and no administrator, the browser prompts for a sign-in through the provider. The identity must belong to `RSSPARROW_OIDC_ADMIN_GROUP`. Only that group can provision the first administrator. Members of the ordinary reader group alone must wait until an administrator exists. With provisioning disabled, the operator must arrange an existing administrator account.

## When the local form stays closed

- An existing administrator or a sealed database prevents local setup. A regular user alone leaves an unsealed setup available. Historical seals are preserved, including those from previous releases. Removing or demoting an administrator cannot reopen the form.
- On the standard stack, setting `RSSPARROW_FIRST_RUN=false` before starting the API disables the local wizard. With local sign-in enabled, the server operator can run `sh scripts/create-user.sh operator Admin` and enter the password privately. Changing this flag cannot override a database seal.
- The standalone and quickstart stacks can provision the first administrator at startup if valid initial credentials are supplied. Leave those options unset to use the browser form.
- Additional browser origins and the `/demo` alias do not expose local administrator creation. Use the primary origin or the deployment's managed sign-in.

## Verify without starting containers

Run `node scripts/first-run-compose-test.cjs` with OpenSSL and Docker Compose available. It uses a temporary directory to check credential preservation and validates the rendered API configuration for local, non-loopback and disabled setup.
