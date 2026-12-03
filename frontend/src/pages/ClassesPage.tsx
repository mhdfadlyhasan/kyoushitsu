import { useEffect, useState } from 'react'
import type { FormEvent } from 'react'
import { apiRequest } from '../lib/api'
import type { Class, ClassDetail, Session, SessionStatus } from '../lib/api'
import { useAuth } from '../lib/auth'
import { Roles } from '../lib/roles'
import SessionPage from './SessionPage'
import './ClassesPage.css'

const sessionLabels: Record<SessionStatus, string> = {
  scheduled: 'Scheduled',
  live: 'Live',
  ended: 'Ended',
}

function errorMessage(error: unknown): string {
  return error instanceof Error ? error.message : 'Something went wrong'
}

function formatSessionTime(value: string): string {
  return new Date(value).toLocaleString()
}

export default function ClassesPage() {
  const { user } = useAuth()

  const [classes, setClasses] = useState<Class[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  const [name, setName] = useState('')
  const [creating, setCreating] = useState(false)
  const [code, setCode] = useState('')
  const [joining, setJoining] = useState(false)

  const [selected, setSelected] = useState<ClassDetail | null>(null)
  const [openingId, setOpeningId] = useState<number | null>(null)

  const [sessions, setSessions] = useState<Session[]>([])
  const [creatingSession, setCreatingSession] = useState(false)
  const [sessionActionId, setSessionActionId] = useState<number | null>(null)
  const [activeSession, setActiveSession] = useState<Session | null>(null)

  const isTeacher = user?.role === Roles.teacher

  useEffect(() => {
    let active = true
    apiRequest<Class[]>('/api/classes')
      .then((data) => {
        if (active) setClasses(data)
      })
      .catch((err: unknown) => {
        if (active) setError(errorMessage(err))
      })
      .finally(() => {
        if (active) setLoading(false)
      })
    return () => {
      active = false
    }
  }, [])

  if (user === null) return null

  const handleCreate = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    setCreating(true)
    setError(null)
    try {
      const created = await apiRequest<ClassDetail>('/api/classes', {
        method: 'POST',
        body: JSON.stringify({ name }),
      })
      setClasses((prev) => [...prev, created.class])
      setName('')
    } catch (err) {
      setError(errorMessage(err))
    } finally {
      setCreating(false)
    }
  }

  const handleJoin = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    setJoining(true)
    setError(null)
    try {
      const joined = await apiRequest<ClassDetail>('/api/classes/join', {
        method: 'POST',
        body: JSON.stringify({ code }),
      })
      setClasses((prev) =>
        prev.some((item) => item.id === joined.class.id) ? prev : [...prev, joined.class],
      )
      setCode('')
    } catch (err) {
      setError(errorMessage(err))
    } finally {
      setJoining(false)
    }
  }

  const openClass = async (target: Class) => {
    setOpeningId(target.id)
    setError(null)
    try {
      const detail = await apiRequest<ClassDetail>(`/api/classes/${target.id}`)
      setSelected(detail)
      setSessions(await apiRequest<Session[]>(`/api/classes/${target.id}/sessions`))
    } catch (err) {
      setError(errorMessage(err))
    } finally {
      setOpeningId(null)
    }
  }

  const createSession = async () => {
    if (selected === null) return
    setCreatingSession(true)
    setError(null)
    try {
      const created = await apiRequest<Session>(`/api/classes/${selected.class.id}/sessions`, {
        method: 'POST',
      })
      setSessions((prev) => [...prev, created])
    } catch (err) {
      setError(errorMessage(err))
    } finally {
      setCreatingSession(false)
    }
  }

  const runSessionAction = async (session: Session, action: 'start' | 'end') => {
    setSessionActionId(session.id)
    setError(null)
    try {
      const updated = await apiRequest<Session>(`/api/sessions/${session.id}/${action}`, {
        method: 'POST',
      })
      setSessions((prev) => prev.map((item) => (item.id === updated.id ? updated : item)))
    } catch (err) {
      setError(errorMessage(err))
    } finally {
      setSessionActionId(null)
    }
  }

  if (selected !== null) {
    const current = selected.class
    const members = selected.members

    if (activeSession !== null) {
      return (
        <SessionPage
          session={activeSession}
          className={current.name}
          onBack={() => setActiveSession(null)}
        />
      )
    }

    return (
      <section className="classes">
        <div className="classes__head">
          <button type="button" className="classes__ghost" onClick={() => setSelected(null)}>
            ← Back
          </button>
          <h1>{current.name}</h1>
          <p>
            Join code <code className="classes__code">{current.join_code}</code>
          </p>
        </div>

        {isTeacher && (
          <div className="classes__members">
            <h2>Members</h2>
            {members && members.length > 0 ? (
              <ul className="classes__member-list">
                {members.map((member) => (
                  <li key={member.user_id} className="classes__member">
                    <span className="classes__member-name">{member.name}</span>
                    <span className="classes__member-email">{member.email}</span>
                  </li>
                ))}
              </ul>
            ) : (
              <p className="classes__muted">No students have joined yet.</p>
            )}
          </div>
        )}

        <div className="classes__sessions">
          <h2>Sessions</h2>
          {isTeacher && (
            <button
              type="button"
              className="classes__primary"
              disabled={creatingSession}
              onClick={() => void createSession()}
            >
              {creatingSession ? 'Creating…' : 'New session'}
            </button>
          )}
          {sessions.length === 0 ? (
            <p className="classes__muted">
              {isTeacher ? 'No sessions yet. Create one to start teaching.' : 'No sessions yet.'}
            </p>
          ) : (
            <ul className="classes__session-list">
              {sessions.map((session) => (
                <li key={session.id} className="classes__session">
                  <span className={`classes__status classes__status--${session.status}`}>
                    {sessionLabels[session.status]}
                  </span>
                  <span className="classes__session-time">
                    {formatSessionTime(session.created_at)}
                  </span>
                  {isTeacher && session.status === 'scheduled' && (
                    <button
                      type="button"
                      className="classes__primary"
                      disabled={sessionActionId === session.id}
                      onClick={() => void runSessionAction(session, 'start')}
                    >
                      {sessionActionId === session.id ? 'Starting…' : 'Start'}
                    </button>
                  )}
                  {isTeacher && session.status === 'live' && (
                    <button
                      type="button"
                      className="classes__ghost"
                      disabled={sessionActionId === session.id}
                      onClick={() => void runSessionAction(session, 'end')}
                    >
                      {sessionActionId === session.id ? 'Ending…' : 'End'}
                    </button>
                  )}
                  <button
                    type="button"
                    className="classes__primary"
                    onClick={() => setActiveSession(session)}
                  >
                    {session.status === 'live' ? 'Open' : 'View'}
                  </button>
                </li>
              ))}
            </ul>
          )}
        </div>
      </section>
    )
  }

  return (
    <section className="classes">
      <div className="classes__head">
        <h1>Classes</h1>
        <p>
          {isTeacher
            ? 'Create a class and share its join code with your students.'
            : 'Join a class with the code from your teacher.'}
        </p>
      </div>

      {isTeacher ? (
        <form className="classes__create" onSubmit={handleCreate}>
          <h2>New class</h2>
          <div className="classes__row">
            <label className="classes__field">
              <span>Class name</span>
              <input
                value={name}
                onChange={(event) => setName(event.target.value)}
                required
              />
            </label>
            <button type="submit" className="classes__primary" disabled={creating}>
              {creating ? 'Creating…' : 'Create class'}
            </button>
          </div>
        </form>
      ) : (
        <form className="classes__create" onSubmit={handleJoin}>
          <h2>Join a class</h2>
          <div className="classes__row">
            <label className="classes__field">
              <span>Join code</span>
              <input
                value={code}
                onChange={(event) => setCode(event.target.value)}
                placeholder="XXX-XXX"
                autoCapitalize="characters"
                required
              />
            </label>
            <button type="submit" className="classes__primary" disabled={joining}>
              {joining ? 'Joining…' : 'Join class'}
            </button>
          </div>
        </form>
      )}

      {error && (
        <p className="classes__error" role="alert">
          {error}
        </p>
      )}

      {loading ? (
        <p className="classes__muted">Loading classes…</p>
      ) : classes.length === 0 ? (
        <p className="classes__muted">
          {isTeacher
            ? 'No classes yet. Create one to get started.'
            : 'No classes yet. Join one with a code.'}
        </p>
      ) : (
        <ul className="classes__list">
          {classes.map((item) => (
            <li key={item.id} className="classes__item">
              <div className="classes__item-main">
                <span className="classes__name">{item.name}</span>
                <span className="classes__item-code">
                  Join code <code>{item.join_code}</code>
                </span>
              </div>
              <button
                type="button"
                className="classes__ghost"
                disabled={openingId === item.id}
                onClick={() => void openClass(item)}
              >
                {openingId === item.id ? 'Opening…' : 'Open'}
              </button>
            </li>
          ))}
        </ul>
      )}
    </section>
  )
}
