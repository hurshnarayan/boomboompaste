export const BUILTIN_PRESETS = [
  {
    id: 'passport',
    label: 'Govt Photo',
    rule: '200x230 20-50kb jpg',
    description: '200x230 px, 20 to 50 KB, JPG',
    portalExample: 'Passport / Govt Portal',
    icon: 'fa-solid fa-id-card',
  },
  {
    id: 'signature',
    label: 'Signature',
    rule: '140x60 10-20kb jpg',
    description: '140x60 px, 10 to 20 KB, JPG',
    portalExample: 'Scanned Ink Signature',
    icon: 'fa-solid fa-signature',
  },
  {
    id: 'us-passport',
    label: 'US Passport',
    rule: '600x600 50-240kb jpg',
    description: '600x600 px, 50 to 240 KB, JPG',
    portalExample: '2x2 in Square ID',
    icon: 'fa-solid fa-passport',
  },
  {
    id: 'upsc',
    label: 'Exam Square',
    rule: '350x350 20-300kb jpg',
    description: '350x350 px, 20 to 300 KB, JPG',
    portalExample: 'Competitive Exam Form',
    icon: 'fa-solid fa-graduation-cap',
  },
  {
    id: 'avatar',
    label: 'Web Avatar',
    rule: '512x512 <=200kb webp',
    description: '512x512 px, max 200 KB, WebP',
    portalExample: 'Profile / Upload Avatar',
    icon: 'fa-solid fa-user-astronaut',
  },
]

const PRESET_ALIASES = {
  govt: 'passport',
  'govt photo': 'passport',
  pan: 'passport',
  sign: 'signature',
  visa: 'us-passport',
  us: 'us-passport',
}

const RE_DIM_SEP = /\b(\d{2,5})\s*(?:x|\*|by)\s*(\d{2,5})\b/i
const RE_WIDTH = /\bw\s*[:=]?\s*(\d{2,5})\b/i
const RE_HEIGHT = /\bh\s*[:=]?\s*(\d{2,5})\b/i
const RE_RANGE = /(?:between\s+)?(\d+(?:\.\d+)?)\s*(kb|mb|k|m)?\s*(?:-|to|and)\s*(\d+(?:\.\d+)?)\s*(kb|mb|k|m)\b/i
const RE_MIN_SIZE = /(?:>=|>|min\s*)\s*(\d+(?:\.\d+)?)\s*(kb|mb|k|m)\b/i
const RE_MAX_SIZE = /(?:<=|<|max\s*|under\s*)?\s*(\d+(?:\.\d+)?)\s*(kb|mb|k|m)\b/i
const RE_FORMAT = /\b(jpe?g|png|webp)\b/i

function toKB(val, unit) {
  const num = Number.parseFloat(val)
  if (!Number.isFinite(num)) return 0
  const u = (unit || 'kb').toLowerCase()
  return u === 'mb' || u === 'm' ? num * 1024 : num
}

function formatKBLabel(kb) {
  if (kb >= 1024) return `${(kb / 1024).toFixed(1).replace(/\.0$/, '')} MB`
  return `${Math.round(kb)} KB`
}

/**
 * Mirrors internal/rules/parser.go so the web UI validates rules identically
 * to the native BoomBoomPaste backend.
 */
export function parseRule(input) {
  const trimmed = (input || '').trim()
  if (!trimmed) {
    return {
      ok: false,
      error: 'enter rules like "200x230 20-50kb jpg" or "passport"',
    }
  }

  let working = trimmed
  let presetName = ''
  let lower = trimmed.toLowerCase()
  if (PRESET_ALIASES[lower]) {
    lower = PRESET_ALIASES[lower]
  }
  const matchedPreset = BUILTIN_PRESETS.find(
    (p) => lower === p.id || lower === p.label.toLowerCase(),
  )
  if (matchedPreset) {
    presetName = matchedPreset.label
    working = matchedPreset.rule
  }

  let width = 0
  let height = 0
  const dimMatch = working.match(RE_DIM_SEP)
  if (dimMatch) {
    width = Number.parseInt(dimMatch[1], 10)
    height = Number.parseInt(dimMatch[2], 10)
  } else {
    const wMatch = working.match(RE_WIDTH)
    const hMatch = working.match(RE_HEIGHT)
    if (wMatch) width = Number.parseInt(wMatch[1], 10)
    if (hMatch) height = Number.parseInt(hMatch[1], 10)
  }

  let minKB = 0
  let maxKB = 0
  const rangeMatch = working.match(RE_RANGE)
  if (rangeMatch) {
    const unitEnd = rangeMatch[4]
    const unitStart = rangeMatch[2] || unitEnd
    minKB = toKB(rangeMatch[1], unitStart)
    maxKB = toKB(rangeMatch[3], unitEnd)
  } else {
    const minMatch = working.match(RE_MIN_SIZE)
    if (minMatch) {
      minKB = toKB(minMatch[1], minMatch[2])
    }
    const maxMatch = working.match(RE_MAX_SIZE)
    if (maxMatch) {
      const candidate = toKB(maxMatch[1], maxMatch[2])
      if (!minMatch || candidate !== minKB) {
        maxKB = candidate
      }
    }
  }

  if (minKB > 0 && maxKB > 0 && minKB > maxKB) {
    ;[minKB, maxKB] = [maxKB, minKB]
  }

  const fmtMatch = working.match(RE_FORMAT)
  let format = fmtMatch ? fmtMatch[1].toLowerCase() : ''
  if (format === 'jpeg') format = 'jpg'

  if (!width && !height && !minKB && !maxKB && !format) {
    return {
      ok: false,
      error: `could not understand "${trimmed}" (try "200x230 20-50kb jpg")`,
    }
  }

  if (!format) {
    format = minKB > 0 || maxKB > 0 ? 'jpg' : 'png'
  }

  const parts = []
  if (width > 0 && height > 0) {
    parts.push(`${width}×${height} px`)
  } else if (width > 0) {
    parts.push(`${width}px wide`)
  } else if (height > 0) {
    parts.push(`${height}px tall`)
  } else {
    parts.push('original size')
  }

  if (minKB > 0 && maxKB > 0) {
    parts.push(`${formatKBLabel(minKB)}–${formatKBLabel(maxKB)}`)
  } else if (maxKB > 0) {
    parts.push(`<= ${formatKBLabel(maxKB)}`)
  } else if (minKB > 0) {
    parts.push(`>= ${formatKBLabel(minKB)}`)
  } else {
    parts.push('auto size')
  }

  parts.push(format.toUpperCase())

  return {
    ok: true,
    spec: {
      rawInput: trimmed,
      presetName,
      width,
      height,
      minKB,
      maxKB,
      format,
      summary: parts.join('  |  '),
    },
  }
}
