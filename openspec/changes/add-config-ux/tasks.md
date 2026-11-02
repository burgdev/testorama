## 1. `[cli]` settings section (internal/config)

- [x] 1.1 `fileCLI` (`project`, `api_url`, `discovery_root`, `env_file`)
      in the file schema — pointer fields, operator-facing docs (JSON
      Schema picks them up via the existing fileRoot reflection), closed
      key set entry for unknown-key suggestions
- [x] 1.2 Strict validation: no empty values, project must be a slug
      (lowercase/digits/dashes), api_url must be http(s) — all with
      file:line context
- [x] 1.3 Client-side reader `config.LoadClientSettings` shared by
      run/watch/upload: same discovery as the server, same strict load,
      zero-config (no file) is empty-and-fine

## 2. Dotfile discovery

- [x] 2.1 Every discovery location accepts both spellings (cwd
      testorama.toml/.testorama.toml, XDG config.toml/.config.toml,
      system testorama.toml/.testorama.toml)
- [x] 2.2 Same-directory duplicates: canonical name wins + loud warning
      (`Config.FileWarnings`) surfaced at serve boot and by doctor

## 3. `testo init` (cmd/testorama/init.go)

- [x] 3.1 Starter file generated FROM `config.Defaults()` (active safe
      defaults: loopback, SQLite, fs, auth=none; commented Postgres/S3/
      keys/TLS + every other section, including `[cli]` examples)
- [x] 3.2 Refuses existing configs unless `--force` (error names the
      file); `--print` = stdout only; next-step banner after write
- [x] 3.3 Dispatch + overview line in main.go

## 4. Tests + docs

- [x] 4.1 Unit: dotfile discovery + duplicate warning, [cli]
      parse/validate, init round-trip (starter parses → loader defaults)
      and refuse/--force/--print
- [x] 4.2 e2e: init round-trip (init → `config export` parses → serve
      boots healthy on the starter file)
- [x] 4.3 Schema goldens regenerated (`just config-schema`); docs:
      configuration.md (discovery + [cli] + init), cli.md (resolution
      order, refusal, discovery walkthrough)
