# PineDrama connector

- This checkout owns PineDrama catalogue metadata only. It must not request or proxy episode media.
- Public discovery is paged and paced; only retire rows after the provider reports a clean end of catalogue.
- `is_limited_free` is title metadata, not an episode-level premium count or playback guarantee.
- Run `go test ./...` and `go vet ./...` before committing. Keep user sessions and secrets out of Git and logs.
- Deployments replace only the PineDrama service.
