# Optional isolated demo workspace

`SMS_DEMO_MODE=true` enables the Demo mode switch on the sign-in page. The normal workspace continues using `DATA_DIR` without importing any fixtures. The demo workspace uses a new private temporary JSON directory, independent service instances, independent setup/recovery/account data and a separate session cookie. The `/demo` frontend only calls `/api/demo/api/...`; it never uses normal school APIs for records. The public `/api/demo/status` endpoint only reports availability. The `/api/health` endpoint is unchanged.

Set `SMS_DEMO_SETUP_KEY` to a separate random 64-character lowercase hexadecimal key (never reuse `SMS_SETUP_KEY`). In demo mode, use **Initial school setup** with this demo key, generate a demo recovery key, appoint a demo administrator, and create/link teacher and student logins as usual. No public/default credentials are provided. Demo records are shared among authorized demo users and are editable according to existing permissions. Do not use real student data or credentials in demo mode.

Local startup (from `backend/`):

```bash
export SMS_DEMO_MODE=true
export SMS_DEMO_SETUP_KEY="$(python3 -c 'import secrets; print(secrets.token_hex(32))')"
# Set SMS_SETUP_KEY independently if normal school setup is required.
go run ./cmd/server
```

Keep the demo key privately for the initial setup. Start Vite normally. Open the sign-in page and toggle Demo mode on; turn it off from the banner to return to the normal workspace. Switching reloads the page and never overwrites or reseeds either active workspace. Demo changes persist while the backend process runs, but a new process creates fresh demo data and requires demo account setup again. Normal data are unaffected. Unset `SMS_DEMO_MODE` or set it to `false` to disable the demo routes on next startup. Existing data seeded by an older installer are not deleted or relocated.

On Render, use the existing Docker deployment; set `SMS_DEMO_MODE=true` and `SMS_DEMO_SETUP_KEY` in Environment. Keep normal `SMS_SETUP_KEY` separate. Ensure `deploy/start-render.sh` unsets both keys after spawning the Go server, before starting Caddy. No persistent disk is required for the demo workspace. The existing `/api/health` cron job is unchanged. Render restarts may erase demo data and also normal data if normal storage is ephemeral.
