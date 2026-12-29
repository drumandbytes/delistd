# site/

The docs site: [delistd.dev](https://delistd.dev/?ref=delistd-site-readme),
built with [Hugo](https://gohugo.io) and deployed to Cloudflare Pages by
`.github/workflows/deploy.yaml` on every push to `main` that touches the broker
data, `site/`, or the guide generator.

## Build locally

```bash
./site/build.sh            # or: ./site/build.sh serve
```

It runs `delistd guides` (writes `site/data/guides.json` and `brokers.json`, which Hugo turns into the directory and the per-broker guide pages in `content/brokers/_content.gotmpl`), `scripts/site-docs`, copies `data/authorities.yaml` in, and builds into `site/public/`. The generated files are gitignored.

## Layout

- `content/`: hand-written pages (`_index.md`, `guides/*.md`, `authorities.md`);
  the guide pages under `/brokers/` come from `content/brokers/_content.gotmpl`.
- `layouts/`: the theme: base, home, directory, docs and guide templates and partials (`partials/guide-body.md` is the body of a broker guide).
- `static/css/`: `site.css` imports `tokens.css` and `base.css`; the Coral palette mirrors the app's (`internal/web/static/css/tokens.css`).
- `static/CNAME`: the custom domain.

## Docs

`/docs/` has the docs of the latest release only, the one release that is
maintained. `scripts/site-docs` reads them from the newest `v*` tag (prerelease tags
don't count), and `build.sh` and the deploy workflow both run it. Every page says
which version it describes.

- `DOCS_WORKTREE=1 ./site/build.sh` builds the unreleased docs from your working
  tree. The accessibility checks use this too.
- Only the user-facing pages listed in `scripts/site-docs/main.go` are published. The
  pages and `data/docs.json` are generated and gitignored; `content/docs/_index*.md`
  are hand-written.
- A new release triggers a deploy (`release: published`), which updates the docs.
- `layouts/index.redirects` sends the old `/docs/<version>/<page>/` addresses to
  `/docs/<page>/`.
- The build needs the release tags: run `git fetch --tags` if it finds none.
