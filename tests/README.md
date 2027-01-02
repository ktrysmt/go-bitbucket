# Tests

As per @ktrysmt's comment [here](https://github.com/ktrysmt/go-bitbucket/pull/122#issuecomment-758373984) tests are being changed so they can be run against both:
1. The actual Bitbucket API
1. The Swagger documentation from Bitbucket ([https://bitbucket.org/api/swagger.json](https://bitbucket.org/api/swagger.json)), using [Stoplight's Prism](https://stoplight.io/open-source/prism)

The latter will eventually be run as part of a CI process using [Github Actions](https://github.com/features/actions).

## Running tests locally against the Bitbucket API

Please refer to [../README.md](../README.md).

# Running test locally against Prism

Run in a shell terminal:
```
make test/swagger/server
```

This adjusts Bitbucket's Swagger document with [mockspec](./mockspec/main.go) and serves the result with Prism.
Prism 3 cannot serve the original document: it answers 500 for schemas with circular references.

Then in another shell terminal session run:
```
make test/swagger
```

No Bitbucket credentials are needed. Prism validates each request, but always answers with the fixed samples of the
Swagger document. So in these runs, a response that does not reflect what the test sent is logged, not reported as a
failure (see `mismatch` in [test_setup.go](./test_setup.go)).
