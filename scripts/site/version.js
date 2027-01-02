// The static pages remain usable if release data is missing or incomplete.
;(async () => {
  const response = await fetch('/version.json', { cache: 'no-store', mode: 'same-origin' })
  if (!response.ok) return
  const { channel, version, tag, compose, install, highlight } = await response.json()
  if (channel !== 'stable' || typeof version !== 'string' || !/^\d+\.\d+\.\d+(?:\.\d+)?$/.test(version) ||
      tag !== 'v' + version || compose !== 'https://github.com/eichhorn/RSSparrow/releases/download/' + tag + '/compose.yaml' ||
      typeof install !== 'string' || !install.includes(compose) ||
      ![highlight?.title, highlight?.description].every(text => typeof text === 'string' && text.trim())) return

  const label = tag + ' · Stable'
  const find = selector => document.querySelector(selector)
  if (find('#install')) {
    const link = find('#install a[href$="/compose.yaml"]')
    const code = find('#commands code')
    const url = Array.from(code.querySelectorAll('span')).find(span => span.textContent === link.href)
    // Keep the original code element used by the Copy button and retain syntax colors when possible.
    if (url && code.textContent.replace(link.href, compose) === install) url.textContent = compose
    else code.textContent = install
    link.href = compose
    find('#install p strong').textContent = label

    const { title, description } = highlight
    const card = find('.road-card[aria-current="step"]')
    const stamp = card.querySelector('small')
    const heading = card.querySelector('strong')
    const copy = card.querySelector('.road-copy')
    // Preserve the longer editorial detail when the current card already matches.
    if (stamp.textContent !== label || heading.textContent !== title || copy.textContent !== description) {
      stamp.textContent = label
      heading.textContent = title
      copy.textContent = description
      card.nextElementSibling.textContent = description
      find('.road-track button.now').setAttribute('aria-label', title + ' · ' + label)
      if (card.getAttribute('aria-pressed') === 'true') {
        find('#milestone-detail small').textContent = label
        find('#milestone-detail h3').textContent = title
        find('#milestone-detail p').textContent = description
      }
    }
  }
  for (const badge of document.querySelectorAll('.brand .version')) badge.textContent = label
})().catch(() => console.warn('RSSparrow release data unavailable.'))
