# Governance

Delistd is an open source project run by [Drumandbytes OÜ](https://drumandbytes.com). It has one maintainer today. This page says how decisions get made, who does what, and what happens when people disagree.

## Roles

| Role | Who | What they do |
|---|---|---|
| Maintainer | [@JustMaris](https://github.com/JustMaris) | Reviews and merges pull requests. Cuts releases (release-please opens the release PR; the maintainer merges it). Triages issues and security reports. Owns the [roadmap](https://delistd.dev/roadmap/) and the [stability contract](docs/stability.md). Holds admin access to the repository, the delistd.dev site, the container registry and the Homebrew tap. |
| Contributor | Anyone who opens an issue, a discussion or a pull request | Proposes changes and reports problems. Follows [CONTRIBUTING.md](CONTRIBUTING.md) and the [code of conduct](https://github.com/drumandbytes/.github/blob/main/CODE_OF_CONDUCT.md). Contributors need no one's permission to start. |

A contributor who has several accepted changes and wants to share the review load can be invited as a maintainer. Nobody has taken that up yet, so the maintainer is currently a single point of contact for everything above.

## How decisions are made

- **Everyday changes** (bug fixes, broker and provider data, docs, translations) are decided in the pull request. The maintainer merges once CI passes and the change fits the project.
- **Larger changes** (a new feature, a refactor, anything that changes what leaves the user's machine, the [stability contract](docs/stability.md), or the security model) start as an issue or a [Discussion](https://github.com/drumandbytes/delistd/discussions). The maintainer decides after the discussion and writes the reasoning down in the thread.
- **Breaking changes** ship only in a major version, as described in [docs/stability.md](docs/stability.md).
- **Direction** is public: the roadmap lists what is planned, what is being considered, and what is not planned.

## Disagreements

Raise it in the issue or pull request where it came up. If it can't be settled there, the maintainer makes the final call and explains it in writing. Conduct problems go to contact@drumandbytes.com, as the code of conduct describes.

## Security

Vulnerability reports follow the [security policy](https://delistd.dev/security/): private reports only, an acknowledgement within 5 working days and an initial assessment within 10.
