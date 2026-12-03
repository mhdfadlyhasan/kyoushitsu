import { useCallback, useEffect, useState } from 'react'
import type { FormEvent } from 'react'
import HandwritingBoard from '../components/HandwritingBoard'
import { apiRequest, sessionSocketUrl } from '../lib/api'
import type { Note, Session } from '../lib/api'
import { useAuth } from '../lib/auth'
import { Roles } from '../lib/roles'
import './SessionPage.css'

type SessionPageProps = {
  session: Session
  className: string
  onBack: () => void
}

const statusLabels = {
  scheduled: 'Scheduled',
  live: 'Live',
  ended: 'Ended',
} as const

function errorMessage(error: unknown): string {
  return error instanceof Error ? error.message : 'Something went wrong'
}

function formatNoteTime(value: string): string {
  return new Date(value).toLocaleTimeString([], {
    hour: '2-digit',
    minute: '2-digit',
  })
}

export default function SessionPage({
  session,
  className,
  onBack,
}: SessionPageProps) {
  const { user } = useAuth()

  const [notes, setNotes] = useState<Note[]>([])
  const [loadingNotes, setLoadingNotes] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [body, setBody] = useState('')
  const [sending, setSending] = useState(false)

  const isTeacher = user?.role === Roles.teacher
  const isStudent = user?.role === Roles.student
  const isLive = session.status === 'live'

  const loadNotes = useCallback(async () => {
    try {
      const data = await apiRequest<Note[]>(`/api/sessions/${session.id}/notes`)
      setNotes(data)
    } catch (err) {
      setError(errorMessage(err))
    } finally {
      setLoadingNotes(false)
    }
  }, [session.id])

  useEffect(() => {
    let active = true
    apiRequest<Note[]>(`/api/sessions/${session.id}/notes`)
      .then((data) => {
        if (active) setNotes(data)
      })
      .catch((err: unknown) => {
        if (active) setError(errorMessage(err))
      })
      .finally(() => {
        if (active) setLoadingNotes(false)
      })
    return () => {
      active = false
    }
  }, [session.id])

  useEffect(() => {
    if (!isStudent || !isLive) return
    const url = sessionSocketUrl(session.id)
    if (url === null) return

    let cancelled = false
    let socket: WebSocket | null = null
    let retry: number | undefined
    let attempts = 0

    const connect = () => {
      socket = new WebSocket(url)
      socket.onopen = () => {
        attempts = 0
      }
      socket.onmessage = (event) => {
        try {
          const data = JSON.parse(String(event.data)) as {
            type?: string
            note?: Note
          }
          if (data.type === 'note' && data.note) {
            const note = data.note
            setNotes((prev) =>
              prev.some((item) => item.id === note.id) ? prev : [...prev, note],
            )
          }
        } catch {
          // Ignore malformed messages.
        }
      }
      socket.onclose = () => {
        if (cancelled) return
        if (attempts >= 5) return
        attempts += 1
        retry = window.setTimeout(() => {
          void loadNotes()
          connect()
        }, 2000)
      }
    }

    connect()

    return () => {
      cancelled = true
      if (retry !== undefined) window.clearTimeout(retry)
      socket?.close()
    }
  }, [isStudent, isLive, session.id, loadNotes])

  if (user === null) return null

  const handleSend = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    const trimmed = body.trim()
    if (trimmed === '') return
    setSending(true)
    setError(null)
    try {
      const created = await apiRequest<Note>(
        `/api/sessions/${session.id}/notes`,
        { method: 'POST', body: JSON.stringify({ body: trimmed }) },
      )
      setNotes((prev) =>
        prev.some((item) => item.id === created.id) ? prev : [...prev, created],
      )
      setBody('')
    } catch (err) {
      setError(errorMessage(err))
    } finally {
      setSending(false)
    }
  }

  return (
    <section className="session">
      <div className="session__head">
        <button type="button" className="session__back" onClick={onBack}>
          ← Back
        </button>
        <div className="session__title">
          <h1>{className}</h1>
          <span className={`session__status session__status--${session.status}`}>
            {statusLabels[session.status]}
          </span>
        </div>
      </div>

      {error && (
        <p className="session__error" role="alert">
          {error}
        </p>
      )}

      {isTeacher && isLive && (
        <>
          <HandwritingBoard
            title="Board"
            description="Presentation surface. Drawing stays on this device and is never sent or stored."
          />

          <form className="session__composer" onSubmit={handleSend}>
            <label className="session__composer-field">
              <span>Send a note to your students</span>
              <textarea
                value={body}
                onChange={(event) => setBody(event.target.value)}
                rows={3}
                placeholder="Type a note…"
              />
            </label>
            <button
              type="submit"
              className="session__send"
              disabled={sending || body.trim() === ''}
            >
              {sending ? 'Sending…' : 'Send note'}
            </button>
          </form>
        </>
      )}

      {isTeacher && !isLive && (
        <p className="session__muted">
          {session.status === 'scheduled'
            ? 'Start this session to open the board and send notes.'
            : 'This session has ended.'}
        </p>
      )}

      <div className="session__notes">
        <h2>{isTeacher ? 'Sent notes' : 'Notes received'}</h2>
        {loadingNotes ? (
          <p className="session__muted">Loading notes…</p>
        ) : notes.length === 0 ? (
          <p className="session__muted">
            {isTeacher
              ? 'No notes sent yet.'
              : isLive
                ? 'Waiting for notes from your teacher…'
                : 'No notes were sent in this session.'}
          </p>
        ) : (
          <ul className="session__note-list">
            {notes.map((note) => (
              <li key={note.id} className="session__note">
                <span className="session__note-body">{note.body}</span>
                <span className="session__note-time">
                  {formatNoteTime(note.created_at)}
                </span>
              </li>
            ))}
          </ul>
        )}
      </div>
    </section>
  )
}
