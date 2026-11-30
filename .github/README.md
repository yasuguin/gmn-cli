<div align="center">
  <img src="assets/gmn-wordmark.svg" alt="Gmn CLI" width="420">

# Gmn CLI — Gemini API and Agent Platform from the terminal

[![Release](https://img.shields.io/github/v/release/yasuguin/gmn-cli?style=flat-square)](https://github.com/yasuguin/gmn-cli/releases/latest)
[![License](https://img.shields.io/github/license/yasuguin/gmn-cli?style=flat-square)](../LICENSE)
[![Homebrew](https://img.shields.io/badge/Homebrew-yasuguin%2Ftap-fbb040?style=flat-square&logo=homebrew)](https://github.com/yasuguin/homebrew-tap)

**English** | [日本語](README.ja.md)

</div>

Gmn CLI (the `gmn` command) is a one-shot command-line client that works with Gemini models through the Gemini API or Agent Platform (formerly Vertex AI). It is built for agents, scripts, and CI: it sends one request and returns the result. It does not edit files or run tools on its own, and it is not the interactive Gemini CLI agent.

```bash
gmn generate "Write a haiku about APIs"
gmn image "A friendly robot mascot" --out ./assets/
gmn transcribe -i meeting.mp3 --format srt --out meeting.srt
```

`gmn` is an unofficial fork of [google-gemini/gemini-api-cli](https://github.com/google-gemini/gemini-api-cli) and is not affiliated with Google. It runs next to the upstream `gemini-api` command without conflict. This README is enough to use gmn. The [upstream README](https://github.com/google-gemini/gemini-api-cli#readme) has more examples of the shared commands.

gmn is a hobby project, developed and published for free by one person. If you find it useful, a coffee would help keep development going.

<a href="https://www.buymeacoffee.com/yasuguin" target="_blank"><img src="https://cdn.buymeacoffee.com/buttons/default-orange.png" alt="Buy Me A Coffee" height="41" width="174"></a>

## What is different

- Gemini API (default): the same behavior as upstream.
- Agent Platform (formerly Vertex AI): the same commands can call Agent Platform with Application Default Credentials (ADC). Use this when you need IAM, audit logs, or VPC Service Controls and cannot hand out API keys. Data Access audit logs for `aiplatform.googleapis.com` are off by default; turn them on in the project to log the calls. Once they are on, both Interactions API calls (`generate`) and `generateContent` calls (`image`) are logged with the caller's account (checked on 2026-11-27; the setting took a minute or two to apply). Upstream has an [open feature request](https://github.com/google-gemini/gemini-api-cli/issues/241) for this.
- Separate config location and command name, so both CLIs can be installed together.

## Install

Pick one. Every option gives you the same `gmn` binary.

### Homebrew (macOS)

Homebrew requires taps outside its official ones to be trusted before it loads their casks, so trust the tap once first.

```bash
brew trust yasuguin/tap
brew install --cask yasuguin/tap/gmn-cli
```

### mise

From GitHub Releases. Needs no Node.js.

```bash
mise use -g github:yasuguin/gmn-cli
```

From npm. Use this when your network blocks GitHub or your CI hits the GitHub API rate limit.

```bash
mise use -g npm:@yasuguin/gmn-cli
```

### npm

Run without installing:

```bash
npx @yasuguin/gmn-cli --help
```

Call Agent Platform without installing, passing the backend and project as flags. `-y` skips npx's install prompt, and `@latest` makes npx resolve the newest release on each call:

```bash
npx -y @yasuguin/gmn-cli@latest generate "Write a haiku about APIs" --backend vertex --project my-project
```

```bash
pnpm dlx @yasuguin/gmn-cli --help
```

Install globally:

```bash
pnpm add -g @yasuguin/gmn-cli
```

### PyPI

Run without installing:

```bash
uvx gmn-cli --help
```

Install as a tool. This provides both the `gmn` and `gmn-cli` commands.

```bash
uv tool install gmn-cli
```

### Install script (macOS and Linux)

```bash
curl -fsSL https://raw.githubusercontent.com/yasuguin/gmn-cli/main/scripts/gmn/install.sh | bash
```

The script downloads the binary from [GitHub Releases](https://github.com/yasuguin/gmn-cli/releases) (tags `gmn-v*`) and checks it against `checksums.txt`. If the check fails, nothing is installed. It installs to `/usr/local/bin` if writable, otherwise `~/.local/bin`.

To choose the directory or pin a version, set `GMN_INSTALL_DIR` and `GMN_VERSION`:

```bash
curl -fsSL https://raw.githubusercontent.com/yasuguin/gmn-cli/main/scripts/gmn/install.sh | GMN_INSTALL_DIR="$HOME/bin" GMN_VERSION=0.1.0 bash
```

### Windows

The install script does not support Windows. Download the zip from [GitHub Releases](https://github.com/yasuguin/gmn-cli/releases).

## Quick start

### Gemini API

```bash
export GEMINI_API_KEY=...        # or: gmn configure
gmn generate "Write a haiku about APIs"
```

### Agent Platform

```bash
gcloud auth application-default login
export GMN_BACKEND=vertex
export GMN_PROJECT=my-project
export GMN_LOCATION=global
gmn whoami
gmn generate "Write a haiku about APIs"
```

Check `whoami` before a paid call. It shows the backend, project, and location, and where each came from.

To save the backend and project once instead of exporting them, run `gmn configure --backend vertex --project my-project`, or run `gmn configure` in a terminal to fill in a form.

## Commands

- `generate "<prompt>"`: text from a prompt. `-i <file>` adds files, `--stdin` reads the prompt from stdin, `--system` sets the system instruction.
- `analyze -i <file> "<question>"`: ask about PDFs, images, audio, video, CSV or text files, and YouTube URLs.
- `transcribe -i <file> --format md|text|json|srt`: transcribe audio or video.
- `image "<prompt>" --out <path>`: generate an image. Add `-i <image>` to edit one.
- `tts "<text>" --out <file>.wav`: speech. `--voice` picks a voice, `--multi-speaker "A=Kore,B=Puck"` reads a dialog.
- `music`, `video`: generate music and video.
- `agent run`, `agent status`, `agent cancel`: run models and managed agents, including in the background.
- `models`, `models list`: the model catalog and the models your credentials can use.
- `files upload`: upload large files (Gemini API only; on Agent Platform, pass a `gs://` URI to `-i`).
- `configure`, `whoami`: save settings, and show the backend, project, and credential in use.
- `feedback`: draft a bug report or a question for this fork.

Run `gmn <command> --help` for every flag and example.

## Flags for scripts and agents

- `--timeout 3m`: always set it from scripts and agents. There is no deadline by default, so a call that gets no reply waits forever.
- `--dry-run`: print the request without sending it. Credentials are masked.
- `-o json`, `--jq '<expr>'`: machine-readable output.
- `--no-interactive`: never prompt or open a form.
- `--agent-mode`: structured errors on stderr, each with a fix.
- Exit codes: `0` ok, `1` runtime error, `2` usage error (including a command Agent Platform does not serve), `3` authentication or authorization error.

`gmn --help-global` lists all global flags (authentication, network, output).

## Use from agents

This repo ships an agent skill ([skills/gmn-cli](../skills/gmn-cli/SKILL.md)) that tells coding agents how to call `gmn`. Install it with the [skills](https://github.com/vercel-labs/skills) CLI:

```bash
npx skills add yasuguin/gmn-cli
```

## Agent Platform settings

Each setting is read in this order, and the first one set wins:

1. Flag: `--backend vertex` (or `agent-platform`, `enterprise`), `--project`, `--location`
2. Environment: `GMN_BACKEND`, `GMN_PROJECT`, `GMN_LOCATION`. If unset, the shared names `GOOGLE_GENAI_USE_ENTERPRISE`, `GOOGLE_GENAI_USE_VERTEXAI`, `GOOGLE_CLOUD_PROJECT`, `GOOGLE_CLOUD_LOCATION` are read
3. Config file `~/.config/gmn/config.yaml`
4. Default: `gemini` backend, location `global`

```yaml
backend: vertex
project: my-project
location: global
```

To write the config file without editing it, pass the same flags to `configure`. An empty value or `--clear backend,project,location` removes a setting. Run `gmn configure` with no flags in a terminal to set them in a form:

```bash
gmn configure --backend vertex --project my-project
```

Authentication with `--backend vertex`:

1. `--access-token`, if given
2. ADC: `GOOGLE_APPLICATION_CREDENTIALS`, the gcloud ADC file, or the metadata server (Cloud Run, GCE, Workload Identity)

To run as a service account:

- Key file: `export GOOGLE_APPLICATION_CREDENTIALS=/path/to/sa-key.json`
- Impersonation without a key: `gcloud auth application-default login --impersonate-service-account=SA_EMAIL`

The account needs `roles/aiplatform.user` on the project.

The token is refreshed per request, so long runs (video polling, long agent runs) do not fail when it expires. The quota project is set to `--project` unless you set `--user-project`.

The API key is not sent to Agent Platform.

Environment variables:

| Variable | Default | Description |
| --- | --- | --- |
| `GEMINI_API_KEY` | none | API key for the Gemini API. Not sent to Agent Platform. |
| `GMN_BACKEND` | `gemini` | `vertex` (or `agent-platform`, `enterprise`) selects Agent Platform, `gemini` the Gemini API. Read by gmn only. |
| `GMN_PROJECT` | none | Google Cloud project for Agent Platform. Read by gmn only. |
| `GMN_LOCATION` | `global` | Agent Platform location. Read by gmn only. |
| `GOOGLE_GENAI_USE_ENTERPRISE` | `false` | Used when `GMN_BACKEND` is unset. `true` or `1` selects Agent Platform. The Google Gen AI SDK's newer name for `GOOGLE_GENAI_USE_VERTEXAI`; takes priority over it, as in the SDK. gmn prints a hint to stderr when it decides the backend. |
| `GOOGLE_GENAI_USE_VERTEXAI` | `false` | Used when `GMN_BACKEND` and `GOOGLE_GENAI_USE_ENTERPRISE` are unset. `true` or `1` selects Agent Platform. The Google Gen AI SDK reads it too, so gmn prints a hint to stderr when it decides the backend. |
| `GOOGLE_CLOUD_PROJECT` | none | Used when `GMN_PROJECT` is unset. |
| `GOOGLE_CLOUD_LOCATION` | `global` | Used when `GMN_LOCATION` is unset. |
| `GOOGLE_APPLICATION_CREDENTIALS` | none | Credentials file for ADC. Takes priority over the gcloud ADC file. |

## Commands on Agent Platform

Verified with real calls on 2026-11-26 and 2026-11-27 against the `global` location, unless noted.

- Works:
  - `generate`, `analyze`, `agent run`, `agent status`, `agent list`
  - `transcribe` (the default model is replaced; see below)
  - `image` through `generateContent`, with 4 models: `gemini-nano-banana-2.1`, `gemini-3.1-flash-image`, `gemini-3-pro-image`, `gemini-2.5-flash-image`. Aspect ratio, size, output MIME type, and image edits work.
  - `tts` through `generateContent`, with 4 models: `gemini-3.8-flash-tts`, `gemini-3.8-flash-lite-tts`, `gemini-3.1-flash-tts-preview`, `gemini-2.5-flash-preview-tts`. `--voice`, `--style`, and `--multi-speaker` (up to 2 speakers) work.
  - `music`, with `lyria-3-pro-preview` (used instead of the default `lyria-3.5`, which Agent Platform does not serve) and `lyria-3-clip-preview`. It writes an MP3 file.
  - `video` with the default `gemini-omni-1.2-flash`
  - `agent cancel`, `agent delete-interaction`, `agent get`, `agent delete`. `agent create` reaches the API, but Agent Platform rejects the base agent `antigravity-preview-09-2026`.
  - `models list`, `models get`
  - Local files in `analyze` and `transcribe` are sent inline if small. Larger media goes through a `gs://` URI, which works in `analyze` and `transcribe`.
- Stops before sending (exit code 2):
  - `files` and `files upload`: use a `gs://` URI in `--input`
  - `environments`, `triggers`, `webhooks`, `voices`, `credentials`
  - `tts --voice-prompt` (custom voices)

Locations:

- Commands that use the Interactions API (all of the above except `image`, `tts`, and `models`) accept `global`, `us`, and `eu` (checked with `generate`). Agent Platform rejects single regions such as `us-central1` for them.
- `image` and `tts` use the location you pass, but each model is served only in some locations. For example, in `us`, `tts` works and the default `image` model is not found.

## Model names

- Use the same model names on both backends.
- With no `--model`, a default that Agent Platform does not serve is replaced, and the replacement is printed to stderr (not with `-o json` or `--agent-mode`). For example, `transcribe` uses `gemini-3.8-flash` instead of `gemini-3.5-transcribe`.
- With an explicit `--model` that Agent Platform does not serve, the command stops and lists alternatives. It does not switch models silently, so a change in cost or quality is visible.
- Verified on Agent Platform (2026-11-26): `gemini-4-hydrogen` (default), `gemini-4-argon`, `gemini-4-carbon`, `gemini-4-neon`, `gemini-3.8-flash`, `gemini-3.7-flash`, `gemini-3.5-flash`.
- Not served: `gemini-2.5-flash`, `gemini-2.5-pro`, `gemini-flash-latest`, `gemini-pro-latest`, `gemma-4-31b-it`.
- `gmn models` lists the offline catalog with each model's Agent Platform status.

## Coexistence with upstream

- Command: `gmn` here, `gemini-api` upstream.
- Config: `~/.config/gmn/config.yaml` here, `~/.config/gemini-api/config.yaml` upstream.
- Keychain service name differs.
- Environment variables with the `GEMINI_` prefix (such as `GEMINI_API_KEY`) are shared by both.

## Following upstream

The fork takes in upstream releases only, not unreleased changes on upstream `main`. Its version number is independent of upstream. `gmn --version` also shows the upstream release it is based on.

## Help

- Bugs and requests: [Issues](https://github.com/yasuguin/gmn-cli/issues) of this fork. Please do not report fork problems upstream. From the terminal or an AI agent, `gmn feedback bug --title "..."` drafts one with your environment filled in, and `--submit` files it with `gh`. Questions and ideas go to [Discussions](https://github.com/yasuguin/gmn-cli/discussions) (`gmn feedback question|idea`). `gmn feedback pr` shows how to open a pull request.
- Changes: [CHANGELOG](../CHANGELOG.md)
- Security: [SECURITY.md](SECURITY.md)
- Contributing: [CONTRIBUTING.md](CONTRIBUTING.md)

## Notices

When you run gmn yourself in a terminal, gmn tells you about new versions on stderr:

- The first run after an upgrade prints one line with a link to what changed.
- At most once a day, gmn asks GitHub (`api.github.com/repos/yasuguin/gmn-cli/releases/latest`) for the latest version while your command runs. The request carries only the gmn version in its User-Agent. If a newer version exists, gmn prints the upgrade command for how you installed it, at most once a day.

Nothing is shown and nothing is sent when gmn runs under an AI agent, in CI, or without a terminal on stderr, nor with `--dry-run`, `--agent-mode`, `-o json`/`--jq`, `--help`, `--version`, `gmn whoami`, `gmn feedback`, or `gmn configure`. stdout is never touched. gmn keeps what it needs in `~/.config/gmn/state.json`. Set `GMN_NO_UPDATE_NOTIFIER=1` to turn both off.

The agent skill stays as the copy you installed, even after gmn is upgraded. At most once a day, gmn looks for `gmn-cli/SKILL.md` in the usual skill folders (`~/.agents/skills`, `~/.claude/skills`, `~/.codex/skills`, `$CLAUDE_CONFIG_DIR/skills`, `$CODEX_HOME/skills`, and the same folders in the current directory). If one is older than this gmn, it prints one line on stderr with the update command, such as `npx skills update gmn-cli -g`. Unlike the notices above, this line also appears under AI agents, because agents are the ones that read the skill. It reads only local files and sends nothing. It is not shown in CI or with `GMN_NO_UPDATE_NOTIFIER=1`.

## Support

If gmn saves you time, you can support its maintenance at [Buy Me a Coffee](https://buymeacoffee.com/yasuguin). It is optional, and gmn works the same either way.

## License

Apache-2.0, the same as upstream. See [LICENSE](../LICENSE). Files changed by this fork are marked with a `gmn:` comment.
