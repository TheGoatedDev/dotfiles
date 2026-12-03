# Boundaries (dependency-cruiser)

Run `depcruise` in CI on `apps/api/src` and `packages/contracts/src`. Check the rule syntax against the current dependency-cruiser docs (`find-docs`) before you add it.

The rules match layer folders by path, so a flat tiny module is checked only by the module boundary rule.

```js
// .dependency-cruiser.cjs
const pkg = (names) => `(^|/)node_modules/(\\.pnpm/[^/]+/node_modules/)?(${names})/`

module.exports = {
  forbidden: [
    {
      name: 'no-cross-module-internals',
      comment: 'Another module is reachable only through its index.ts.',
      severity: 'error',
      from: { path: '^apps/api/src/modules/([^/]+)/' },
      to: {
        path: '^apps/api/src/modules/[^/]+/',
        pathNot: ['^apps/api/src/modules/$1/', '^apps/api/src/modules/[^/]+/index\\.ts$'],
      },
    },
    {
      name: 'domain-is-pure',
      comment: 'domain imports only domain, shared-kernel and neverthrow.',
      severity: 'error',
      from: { path: '^apps/api/src/modules/[^/]+/domain/' },
      to: {
        pathNot: ['^apps/api/src/modules/[^/]+/domain/', '^apps/api/src/shared-kernel/', pkg('neverthrow')],
      },
    },
    {
      name: 'application-not-infrastructure',
      severity: 'error',
      from: { path: '^apps/api/src/modules/[^/]+/application/' },
      to: { path: ['^apps/api/src/modules/[^/]+/infrastructure/', '^apps/api/src/infrastructure/'] },
    },
    {
      name: 'contracts-standalone',
      comment: 'contracts import only themselves, zod and @hono/zod-openapi.',
      severity: 'error',
      from: { path: '^packages/contracts/src/' },
      to: { pathNot: ['^packages/contracts/src/', pkg('zod|@hono/zod-openapi')] },
    },
    {
      name: 'no-app-imports-in-packages',
      severity: 'error',
      from: { path: '^packages/' },
      to: { path: '^apps/' },
    },
  ],
  options: {
    tsConfig: { fileName: 'tsconfig.json' },
    doNotFollow: { path: 'node_modules' },
  },
}
```

Add a rule only when a real mistake shows up in review. Do not pre-build rules for problems you have not had.
