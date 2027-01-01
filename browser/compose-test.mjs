import { strict as assert } from 'node:assert'
import { readFileSync } from 'node:fs'

// Inspect the effective model after merging the base stack and the overlay.
// Never print the model, which may contain application configuration.
const { services, networks } = JSON.parse(readFileSync(0, 'utf8'))
const { browser, gateway } = services
const api = services.api || services.rssparrow
assert.equal(api.environment.RSSPARROW_BROWSER, '1')
assert.equal(gateway.image, api.image)
assert.deepEqual(gateway.command, ['browser-gateway'])
assert.equal(browser.pull_policy, 'never')
assert.ok(browser.healthcheck.test.includes('health.mjs'))
assert.deepEqual(Object.keys(browser.networks), ['browser-private'])
assert.deepEqual(Object.keys(gateway.networks).sort(), ['browser-egress', 'browser-private'])
assert.equal(networks['browser-private'].internal, true)
assert.ok(!networks['browser-egress'].internal)
const subnets = ['browser-private', 'browser-egress'].map(name => networks[name].ipam.config[0].subnet)
assert.ok(subnets.every(Boolean))
assert.notEqual(...subnets)
for (const service of [browser, gateway]) {
  assert.equal(service.user, '65532:65532')
  assert.equal(service.read_only, true)
  assert.deepEqual(service.cap_drop, ['ALL'])
  assert.ok(service.security_opt.includes('no-new-privileges:true'))
  assert.ok(!service.privileged && !service.ports?.length && !service.secrets?.length)
  assert.ok(!Object.keys(service.environment || {}).length)
}
assert.ok(!gateway.volumes?.length)
assert.equal(browser.volumes.length, 1)
for (const service of Object.values(services)) {
  const ipc = service.volumes?.find(v => v.source === 'browser-ipc')
  if (service === api || service === browser) {
    assert.equal(ipc?.type, 'volume')
    assert.equal(ipc.target, '/ipc')
    assert.equal(!!ipc.read_only, service === api)
  } else {
    assert.ok(!ipc)
  }
  if (service !== gateway && service !== browser) {
    for (const net of Object.keys(service.networks || {})) {
      assert.ok(net !== 'browser-private' && net !== 'browser-egress')
    }
  }
}
console.log('Consent preview isolation checks passed')
