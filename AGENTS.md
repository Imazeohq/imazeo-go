# Working on Imazeo for Go

This repository builds the independent `github.com/Imazeohq/imazeo-go` module. Keep the existing module path and support Go 1.22. Restrict SDK methods to project API-key operations. Exclude customer and admin sessions.

- Check the reviewed contract, controllers and request validators before changing a method. Preserve exported signatures. Use `context.Context` first, functional client options and byte slices for files.
- Refresh the [contract snapshot](openapi/README.md) and exercise changed requests through the offline handler in [contract_test.go](contract_test.go).
- Keep keys, passwords and document contents out of URLs, saved request snapshots and logs. Use runnable examples and real public links.
- Run [module verification](RELEASE.md#verify-the-module) and update the [guide](GUIDE.md) and examples with the source. Record published versions in the [changelog](CHANGELOG.md).
- Obtain maintainer approval before tagging or publishing. Follow the [release procedure](RELEASE.md) and keep the version sync hook intact.
