import { request } from 'node:http'

// Neither request opens a publisher page or consumes a browser session.
function check(target, expected) {
  return new Promise((resolve, reject) => {
    const req = request({ ...target, agent: false, signal: AbortSignal.timeout(3000) }, res => {
      res.resume()
      if (res.statusCode === expected) resolve()
      else reject(new Error('Unexpected service response'))
    })
    req.on('error', reject)
    req.end()
  })
}

// The IPC service requires POST and the CONNECT gateway rejects plain GET.
await Promise.all([
  check({ socketPath: '/ipc/browser.sock' }, 400),
  check({ host: 'gateway', port: 3128 }, 403)
])
