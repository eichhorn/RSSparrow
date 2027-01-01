'use strict'

const {execute, recover} = require('./publish.cjs')

const operations = [
  ['authenticate', 'Verify GitHub', 'Check the signed payload, reject replays and reserve the site writer'],
  ['validate', 'Validate Release', 'Check the stable release, image digest, installer and handbook files'],
  ['prepare', 'Prepare Snapshot', 'Check the current release and copy public assets to an inactive directory'],
  ['release', 'Write Release Metadata', 'Write the verified release.json to the inactive snapshot'],
  ['website', 'Update Website', 'Refresh version labels, installer links and the roadmap'],
  ['handbook', 'Update Handbook', 'Save the verified handbook pages and shared assets'],
  ['activate', 'Activate Snapshot', 'Switch both sites together and keep the previous snapshot available'],
  ['checkWebsite', 'Check Website', 'Compare the live website and release.json with the activated files over HTTPS'],
  ['checkHandbook', 'Check Handbook', 'Compare every published handbook page and asset over HTTPS'],
  ['commit', 'Confirm Publication', 'Keep the verified snapshot and issue a receipt for GitHub'],
  ['rollback', 'Restore Previous Snapshot', 'Discard incomplete files or restore both sites after a failed check']
]

class RssparrowPublish {
  constructor() {
    this.description = {
      displayName: 'RSSparrow Website',
      name: 'rssparrowPublish',
      icon: 'file:rssparrow.svg',
      group: ['output'],
      version: 1,
      description: 'Perform one step of a signed RSSparrow website and handbook publication',
      defaults: {name: 'RSSparrow Website'},
      inputs: ['main'],
      outputs: ['main'],
      properties: [{
        displayName: 'Operation', name: 'operation', type: 'options', noDataExpression: true,
        default: 'authenticate', required: true,
        options: operations.map(([value, name, description]) => ({value, name, description, action: name})),
        description: 'Each step belongs to the current signed webhook execution. No file paths or URLs are accepted.'
      }]
    }
    try { recover() } catch { console.error('RSSparrow site recovery needs attention') }
  }

  async execute() {
    const operation = this.getNodeParameter('operation', 0)
    const items = this.getInputData()
    let input = items.length === 1 ? items[0].json : null
    if (operation === 'checkWebsite' || operation === 'checkHandbook') {
      // The HTTP node's text mode can reserialize JSON. Preserve bytes, including whitespace.
      const statusCode = input?.statusCode
      let body
      if (statusCode === 200 && items[0].binary?.page) {
        try { body = await this.helpers.getBinaryDataBuffer(0, 'page') } catch { /* Treat a missing body as a failed check. */ }
      }
      input = {statusCode, body}
    }
    const result = await execute(String(this.getExecutionId() ?? ''), operation, input)
    return [[{json: result, pairedItem: {item: 0}}]]
  }
}

module.exports = {RssparrowPublish}
