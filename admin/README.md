# Apply kubernetes configuration

Merge a PR that changes some `config/foo/org.yaml` and then run the following:
```shell
# Displays what it would do without making changes until you add the confirm flag
./admin/update.sh --github-token-path ~/path-to-my-token # --confirm
```

This will default to a dry-run mode, displaying what changes it intends to make without actually updating anything on github.
It will apply the change if you send it the `--confirm` flag.

It also runs `make test` to validate the config.

Assuming everything works the tool should output something like the following:
```console
{"client":"github","component":"peribolos","level":"info","msg":"Throttle(300, 100)","time":"2018-08-10T17:42:15-07:00"}
{"client":"github","component":"peribolos","level":"info","msg":"GetOrg(kubernetes-incubator)","time":"2018-08-10T17:42:15-07:00"}
{"client":"github","component":"peribolos","level":"info","msg":"ListOrgInvitations(kubernetes-incubator)","time":"2018-08-10T17:42:17-07:00"}
...
```

## Organization roles

See the [organization roles policy](https://git.k8s.io/community/github-management/permissions.md#organization-roles) for who can hold a role.

Assign existing GitHub organization roles to teams with a `roles` block in `config/<org>/org.yaml`. `teams.yaml` files cannot declare roles.

```yaml
roles:
  security_manager:
    teams:
    - security-response-committee
```

The role must already exist in GitHub. Declaring a role makes peribolos remove any direct assignment of it that isn't in the config, so run `peribolos --dump <org>` first and copy existing assignments.

Happy administering!
