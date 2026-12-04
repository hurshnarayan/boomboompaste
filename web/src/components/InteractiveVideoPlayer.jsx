import { useEffect, useState } from 'react'

/**
 * Clean looping product-demo window (HeyClicky-style): no bottom scrubber bar,
 * no timestamps, no loading clutter — click anywhere on the stage to pause/resume.
 */
export default function InteractiveVideoPlayer({
  title,
  duration = 12,
  wallpaper = 'cobalt',
  aspect = 'wide',
  renderScene,
  autoPlay = true,
}) {
  const [playing, setPlaying] = useState(autoPlay)
  const [time, setTime] = useState(0)

  useEffect(() => {
    if (!playing) return
    let last = performance.now()
    let rafId = 0

    const tick = (now) => {
      const dt = (now - last) / 1000
      last = now
      setTime((prev) => {
        const next = prev + dt
        return next >= duration ? next % duration : next
      })
      rafId = requestAnimationFrame(tick)
    }

    rafId = requestAnimationFrame(tick)
    return () => cancelAnimationFrame(rafId)
  }, [playing, duration])

  const progressPct = Math.min(100, Math.max(0, (time / duration) * 100))

  return (
    <div className={`ivp-frame wallpaper-${wallpaper} aspect-${aspect}`}>
      <div className="ivp-window">
        <div className="ivp-titlebar">
          <div className="ivp-win-dots">
            <span />
            <span />
            <span />
          </div>
          <div className="ivp-win-title">
            <span>{title}</span>
          </div>
          <div className="ivp-win-spacer" />
        </div>

        <div
          className="ivp-stage"
          onClick={() => setPlaying((p) => !p)}
          role="button"
          tabIndex={0}
          aria-label={playing ? `Pause ${title}` : `Play ${title}`}
          onKeyDown={(e) => {
            if (e.key === ' ' || e.key === 'Enter') {
              e.preventDefault()
              setPlaying((p) => !p)
            }
          }}
        >
          {renderScene({ time, progressPct, playing })}

          <button
            type="button"
            className="ivp-corner-toggle"
            aria-label={playing ? 'Pause demo' : 'Play demo'}
            onClick={(e) => {
              e.stopPropagation()
              setPlaying((p) => !p)
            }}
          >
            <i className={playing ? 'fa-solid fa-pause' : 'fa-solid fa-play'} />
          </button>

          {!playing && (
            <div className="ivp-paused-overlay">
              <span className="ivp-play-circle">
                <i className="fa-solid fa-play" />
              </span>
            </div>
          )}
        </div>
      </div>
    </div>
  )
}
