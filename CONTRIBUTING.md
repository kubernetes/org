# Contributing guidelines

This guide is for anyone making or reviewing a change in this repo.

## Sign the CLA

Kubernetes projects require that you sign a Contributor License Agreement (CLA) before we can accept your pull requests.  Please see https://git.k8s.io/community/CLA.md for more info

## How this repo works

Peribolos applies merged changes to GitHub.

- `config/<org>/org.yaml`: org members, admins, roles, and some teams
- `config/<org>/<group>/teams.yaml`: teams approved by that group's leads through `OWNERS`
- `config/restrictions.yaml`: which repos the teams in each file can be given access to. SIG leads approve their own `teams.yaml`, so this keeps them to their SIG's repos. Add a repo under the SIG that owns it. Teams in a file without an entry can't be given access to any repo.

## Which policy applies

| Change | Policy |
|---|---|
| Add a new org member | [Membership requirements][membership], [processing a request][procedure] |
| Add an existing member to another org | [Kubernetes ecosystem][ecosystem] |
| Create, rename, or change a team | [Team guidance][teams] |
| Give a team access to a repo | [Repository permissions][permissions] |
| Add a new repo | [Repository guidelines][repos] |
| Change SIG or WG leads | [Leadership changes][leads] |
| Assign an org role | [Organization roles][roles], [how to declare one](admin/README.md#organization-roles) |
| Remove a member | [Removing members][removing] |

## Membership changes

- Existing membership means an entry in another `config/<org>/org.yaml` on `main`. Use the same username casing as that entry.
- Change one person per commit, separate from any team changes:
  - `add <username> to <org>, <org>`
  - `remove <username> from <org>, <org>`
- `make add-members WHO=user1,user2 REPOS=kubernetes,kubernetes-sigs` edits the files and creates the commits.
- Someone removed from an org is also removed from that org's teams.

## Before you open a PR

- Run `make test` to check the merged config, and `make verify` to check `restrictions.yaml`, formatting, and license headers. Both run on every PR.
- Put issue references such as `Fixes #123` in the PR description. In a commit message or PR title, a closing keyword with an issue number blocks the merge.

[ecosystem]: https://git.k8s.io/community/community-membership.md#kubernetes-ecosystem
[leads]: https://git.k8s.io/community/contributors/chairs-and-techleads/leadership-changes.md
[membership]: https://git.k8s.io/community/community-membership.md#requirements
[permissions]: https://git.k8s.io/community/github-management/permissions.md#repository-level-permissions
[procedure]: https://git.k8s.io/community/github-management/new-membership-procedure.md
[removing]: https://git.k8s.io/community/community-membership.md#removing-members
[repos]: https://git.k8s.io/community/github-management/kubernetes-repositories.md
[roles]: https://git.k8s.io/community/github-management/permissions.md#organization-roles
[teams]: https://git.k8s.io/community/github-management/permissions.md#team-guidance
