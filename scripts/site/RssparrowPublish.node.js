'use strict'

const {publish, recover} = require('./publish.cjs')

class RssparrowPublish {
  constructor() {
    this.description = {
      displayName: 'RSSparrow Stable Website',
      name: 'rssparrowPublish',
      group: ['output'],
      version: 1,
      description: 'Verify the signed GitHub bundle and publish both static sites',
      defaults: {name: 'Publish RSSparrow website'},
      inputs: ['main'],
      outputs: ['main'],
      properties: []
    }
    try { recover() } catch { console.error('RSSparrow site recovery needs attention') }
  }

  async execute() {
    const items = this.getInputData()
    const result = items.length === 1 ? await publish(items[0].json, this.getExecutionId()) :
      {code: 400, result: {status: 'rejected'}}
    return [[{json: result, pairedItem: {item: 0}}]]
  }
}

module.exports = {RssparrowPublish}
