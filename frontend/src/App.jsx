import { Component, useCallback, useEffect, useMemo, useRef, useState } from 'react'
import axios from 'axios'
import './App.css'

const api = axios.create({ baseURL: '/api', timeout: 10000 })

// ---------- Icon SVG (không phụ thuộc font emoji) ----------
const Svg = ({ size = 18, children, ...rest }) => (
  <svg
    width={size}
    height={size}
    viewBox="0 0 24 24"
    fill="none"
    stroke="currentColor"
    strokeWidth="2"
    strokeLinecap="round"
    strokeLinejoin="round"
    aria-hidden="true"
    {...rest}
  >
    {children}
  </svg>
)

const IconBook = ({ size = 26 }) => (
  <Svg size={size}>
    <path d="M4 19.5A2.5 2.5 0 0 1 6.5 17H20" />
    <path d="M6.5 2H20v20H6.5A2.5 2.5 0 0 1 4 19.5v-15A2.5 2.5 0 0 1 6.5 2z" />
    <path d="M8 7h8M8 11h6" />
  </Svg>
)
const IconSearch = ({ size = 16 }) => (
  <Svg size={size}>
    <circle cx="11" cy="11" r="7" />
    <path d="M21 21l-4.35-4.35" />
  </Svg>
)
const IconPin = ({ size = 16, filled = false }) => (
  <Svg size={size} fill={filled ? 'currentColor' : 'none'}>
    <path d="M12 21s7-6.1 7-11a7 7 0 1 0-14 0c0 4.9 7 11 7 11z" />
    <circle cx="12" cy="10" r="2.6" fill={filled ? '#fff' : 'none'} />
  </Svg>
)
const IconEdit = ({ size = 16 }) => (
  <Svg size={size}>
    <path d="M12 20h9" />
    <path d="M16.5 3.5a2.1 2.1 0 0 1 3 3L7 19l-4 1 1-4L16.5 3.5z" />
  </Svg>
)
const IconTrash = ({ size = 16 }) => (
  <Svg size={size}>
    <path d="M3 6h18M8 6V4h8v2M6 6l1 14h10l1-14M10 11v6M14 11v6" />
  </Svg>
)
const IconPlus = ({ size = 16 }) => (
  <Svg size={size}>
    <path d="M12 5v14M5 12h14" />
  </Svg>
)
const IconX = ({ size = 18 }) => (
  <Svg size={size}>
    <path d="M6 6l12 12M18 6L6 18" />
  </Svg>
)
const IconAlert = ({ size = 17 }) => (
  <Svg size={size}>
    <path d="M12 3l10 18H2L12 3z" />
    <path d="M12 10v5" />
    <path d="M12 18h.01" />
  </Svg>
)
const IconCheck = ({ size = 17 }) => (
  <Svg size={size}>
    <path d="M20 6L9 17l-5-5" />
  </Svg>
)
const IconInfo = ({ size = 17 }) => (
  <Svg size={size}>
    <circle cx="12" cy="12" r="9" />
    <path d="M12 11v5" />
    <path d="M12 8h.01" />
  </Svg>
)
const IconNote = ({ size = 48 }) => (
  <Svg size={size}>
    <rect x="4" y="3" width="16" height="18" rx="2.5" />
    <path d="M8 8h8M8 12h8M8 16h5" />
  </Svg>
)
const IconChevron = ({ size = 14, up = false }) => (
  <Svg size={size}>
    {up ? <path d="M6 15l6-6 6 6" /> : <path d="M6 9l6 6 6-6" />}
  </Svg>
)

// ---------- Tiện ích ----------
function errMessage(e, fallback) {
  if (e?.code === 'ECONNABORTED') return 'Máy chủ phản hồi quá chậm, thử lại nhé.'
  if (e?.response) {
    const msg = e.response.data?.error
    if (msg) return msg
    if (e.response.status === 404) return 'Không tìm thấy ghi chú (có thể đã bị xoá).'
    if (e.response.status >= 500) return 'Máy chủ đang gặp lỗi, thử lại sau ít phút.'
    return `Yêu cầu thất bại (HTTP ${e.response.status}).`
  }
  return fallback || 'Không kết nối được máy chủ. Kiểm tra mạng rồi thử lại.'
}

function timeAgo(iso) {
  const t = new Date(iso).getTime()
  if (Number.isNaN(t)) return ''
  const s = Math.max(0, Math.floor((Date.now() - t) / 1000))
  if (s < 45) return 'vừa xong'
  if (s < 3600) return `${Math.floor(s / 60)} phút trước`
  if (s < 86400) return `${Math.floor(s / 3600)} giờ trước`
  if (s < 86400 * 7) return `${Math.floor(s / 86400)} ngày trước`
  return new Date(t).toLocaleDateString('vi-VN')
}

function splitTags(text) {
  return String(text || '')
    .split(',')
    .map((t) => t.trim())
    .filter(Boolean)
}

// ---------- Error boundary: lỗi render không làm trắng trang ----------
class ErrorBoundary extends Component {
  constructor(props) {
    super(props)
    this.state = { error: null }
  }
  static getDerivedStateFromError(error) {
    return { error }
  }
  render() {
    if (this.state.error) {
      return (
        <div className="fatal">
          <h1>Ứng dụng gặp sự cố hiển thị</h1>
          <p>{String(this.state.error.message || this.state.error)}</p>
          <button type="button" className="btn primary" onClick={() => window.location.reload()}>
            Tải lại trang
          </button>
        </div>
      )
    }
    return this.props.children
  }
}

// ---------- Modal dùng chung ----------
function Modal({ title, onClose, children, wide }) {
  const boxRef = useRef(null)
  useEffect(() => {
    const onKey = (e) => {
      if (e.key === 'Escape') onClose()
    }
    document.addEventListener('keydown', onKey)
    const prev = document.activeElement
    const first = boxRef.current?.querySelector('input, textarea, button')
    first?.focus?.()
    return () => {
      document.removeEventListener('keydown', onKey)
      prev?.focus?.()
    }
  }, [onClose])

  return (
    <div className="overlay" onMouseDown={(e) => e.target === e.currentTarget && onClose()}>
      <div className={`modal ${wide ? 'wide' : ''}`} role="dialog" aria-modal="true" aria-label={title} ref={boxRef}>
        <div className="modal-head">
          <h2>{title}</h2>
          <button type="button" className="icon-btn" onClick={onClose} aria-label="Đóng">
            <IconX />
          </button>
        </div>
        {children}
      </div>
    </div>
  )
}

// ---------- Form thêm / sửa ghi chú ----------
function NoteForm({ note, onClose, onSaved }) {
  const editing = Boolean(note?.id)
  const [title, setTitle] = useState(note?.title || '')
  const [content, setContent] = useState(note?.content || '')
  const [tagsText, setTagsText] = useState((note?.tags || []).join(', '))
  const [pinned, setPinned] = useState(Boolean(note?.pinned))
  const [saving, setSaving] = useState(false)
  const [error, setError] = useState('')

  const titleLeft = 200 - title.length
  const tagPreview = useMemo(() => splitTags(tagsText), [tagsText])

  const submit = async (e) => {
    e.preventDefault()
    setError('')
    if (!title.trim()) {
      setError('Tiêu đề không được để trống.')
      return
    }
    if (title.trim().length > 200) {
      setError('Tiêu đề tối đa 200 ký tự.')
      return
    }
    if (content.length > 20000) {
      setError('Nội dung tối đa 20.000 ký tự.')
      return
    }
    setSaving(true)
    try {
      const payload = { title: title.trim(), content, tags: tagPreview, pinned }
      const res = editing ? await api.put(`/notes/${note.id}`, payload) : await api.post('/notes', payload)
      onSaved(res.data, editing)
    } catch (err) {
      setError(errMessage(err, 'Không lưu được ghi chú.'))
    } finally {
      setSaving(false)
    }
  }

  return (
    <Modal title={editing ? 'Sửa ghi chú' : 'Ghi chú mới'} onClose={saving ? () => {} : onClose} wide>
      <form className="note-form" onSubmit={submit} noValidate>
        <label className="field">
          <span className="field-label">
            Tiêu đề <em>*</em>
          </span>
          <input
            type="text"
            value={title}
            maxLength={200}
            placeholder="Ví dụ: Ý tưởng cho buổi họp nhóm"
            onChange={(e) => setTitle(e.target.value)}
            disabled={saving}
            autoFocus
            aria-invalid={Boolean(error) && !title.trim()}
          />
          <span className={`counter ${titleLeft < 20 ? 'warn' : ''}`}>{titleLeft} ký tự còn lại</span>
        </label>

        <label className="field">
          <span className="field-label">Nội dung</span>
          <textarea
            rows={7}
            value={content}
            maxLength={20000}
            placeholder="Viết nội dung ghi chú…"
            onChange={(e) => setContent(e.target.value)}
            disabled={saving}
          />
        </label>

        <label className="field">
          <span className="field-label">Tag</span>
          <input
            type="text"
            value={tagsText}
            placeholder="cách nhau bởi dấu phẩy, vd: học-tập, devops"
            onChange={(e) => setTagsText(e.target.value)}
            disabled={saving}
          />
          <span className="hint">
            Tag chỉ gồm chữ, số, gạch ngang (-) hoặc gạch dưới (_); tối đa 10 tag.
            {tagPreview.length > 0 && (
              <span className="tag-preview">
                {tagPreview.map((t, i) => (
                  <span className="tag" key={`${t}-${i}`}>
                    #{t.replace(/^#/, '').toLowerCase()}
                  </span>
                ))}
              </span>
            )}
          </span>
        </label>

        <label className="check">
          <input type="checkbox" checked={pinned} onChange={(e) => setPinned(e.target.checked)} disabled={saving} />
          <span>Ghim ghi chú lên đầu danh sách</span>
        </label>

        {error && (
          <div className="form-error" role="alert">
            <IconAlert /> <span>{error}</span>
          </div>
        )}

        <div className="modal-foot">
          <button type="button" className="btn ghost" onClick={onClose} disabled={saving}>
            Huỷ
          </button>
          <button type="submit" className="btn primary" disabled={saving}>
            {saving ? 'Đang lưu…' : editing ? 'Lưu thay đổi' : 'Tạo ghi chú'}
          </button>
        </div>
      </form>
    </Modal>
  )
}

// ---------- Thẻ ghi chú ----------
function NoteCard({ note, onEdit, onDelete, onTogglePin, busy }) {
  const [expanded, setExpanded] = useState(false)
  const long = note.content.length > 320

  return (
    <article className={`note-card ${note.pinned ? 'pinned' : ''}`}>
      <div className="note-top">
        {note.pinned && (
          <span className="pin-badge" title="Đã ghim">
            <IconPin size={12} filled /> Ghim
          </span>
        )}
        <div className="note-actions">
          <button
            type="button"
            className={`icon-btn ${note.pinned ? 'active' : ''}`}
            onClick={() => onTogglePin(note)}
            disabled={busy}
            title={note.pinned ? 'Bỏ ghim' : 'Ghim lên đầu'}
            aria-label={note.pinned ? 'Bỏ ghim' : 'Ghim lên đầu'}
          >
            <IconPin filled={note.pinned} />
          </button>
          <button type="button" className="icon-btn" onClick={() => onEdit(note)} title="Sửa" aria-label="Sửa ghi chú">
            <IconEdit />
          </button>
          <button
            type="button"
            className="icon-btn danger"
            onClick={() => onDelete(note)}
            title="Xoá"
            aria-label="Xoá ghi chú"
            disabled={busy}
          >
            <IconTrash />
          </button>
        </div>
      </div>

      <h3 className="note-title">{note.title}</h3>
      {note.content && <p className={`note-content ${long && !expanded ? 'clamp' : ''}`}>{note.content}</p>}
      {long && (
        <button type="button" className="link-btn" onClick={() => setExpanded((v) => !v)}>
          {expanded ? 'Thu gọn' : 'Xem thêm'} <IconChevron up={expanded} />
        </button>
      )}

      {note.tags?.length > 0 && (
        <div className="note-tags">
          {note.tags.map((t) => (
            <span className="tag" key={t}>
              #{t}
            </span>
          ))}
        </div>
      )}

      <footer className="note-foot">
        <span title={new Date(note.updatedAt).toLocaleString('vi-VN')}>Cập nhật {timeAgo(note.updatedAt)}</span>
      </footer>
    </article>
  )
}

function SkeletonGrid() {
  return (
    <div className="grid" aria-hidden="true">
      {[0, 1, 2, 3, 4, 5].map((i) => (
        <div className="note-card skeleton" key={i}>
          <div className="sk sk-title" />
          <div className="sk sk-line" />
          <div className="sk sk-line" />
          <div className="sk sk-line short" />
          <div className="sk sk-tags" />
        </div>
      ))}
    </div>
  )
}

// ---------- Ứng dụng chính ----------
function NotesApp() {
  const [notes, setNotes] = useState([])
  const [stats, setStats] = useState({ total: 0, pinned: 0, tags: [] })
  const [loading, setLoading] = useState(true)
  const [refreshing, setRefreshing] = useState(false)
  const [error, setError] = useState('')

  const [query, setQuery] = useState('')
  const [debouncedQ, setDebouncedQ] = useState('')
  const [tagFilter, setTagFilter] = useState('')
  const [pinnedFilter, setPinnedFilter] = useState('all')

  const [modal, setModal] = useState(null) // null | {mode:'create'} | {mode:'edit', note}
  const [toDelete, setToDelete] = useState(null)
  const [deleting, setDeleting] = useState(false)
  const [busyId, setBusyId] = useState(null)
  const [toast, setToast] = useState(null)
  const toastTimer = useRef(null)

  const showToast = useCallback((type, msg) => {
    setToast({ type, msg })
    clearTimeout(toastTimer.current)
    toastTimer.current = setTimeout(() => setToast(null), 3800)
  }, [])

  useEffect(() => {
    const t = setTimeout(() => setDebouncedQ(query.trim()), 300)
    return () => clearTimeout(t)
  }, [query])

  const loadNotes = useCallback(
    async (silent = false) => {
      if (silent) setRefreshing(true)
      else setLoading(true)
      try {
        const params = {}
        if (debouncedQ) params.q = debouncedQ
        if (tagFilter) params.tag = tagFilter
        if (pinnedFilter === 'pinned') params.pinned = 'true'
        if (pinnedFilter === 'unpinned') params.pinned = 'false'
        const res = await api.get('/notes', { params })
        setNotes(Array.isArray(res.data) ? res.data : [])
        setError('')
      } catch (e) {
        setError(errMessage(e, 'Không tải được danh sách ghi chú.'))
      } finally {
        setLoading(false)
        setRefreshing(false)
      }
    },
    [debouncedQ, tagFilter, pinnedFilter],
  )

  const loadStats = useCallback(async () => {
    try {
      const res = await api.get('/stats')
      setStats(res.data || { total: 0, pinned: 0, tags: [] })
    } catch {
      /* stats chỉ là phụ — lỗi không chặn giao diện */
    }
  }, [])

  useEffect(() => {
    loadNotes()
  }, [loadNotes])

  useEffect(() => {
    loadStats()
  }, [loadStats])

  const refreshAll = useCallback(() => {
    loadNotes(true)
    loadStats()
  }, [loadNotes, loadStats])

  const onSaved = (_saved, editing) => {
    setModal(null)
    showToast('success', editing ? 'Đã lưu thay đổi.' : 'Đã tạo ghi chú mới.')
    refreshAll()
  }

  const confirmDelete = async () => {
    if (!toDelete) return
    setDeleting(true)
    try {
      await api.delete(`/notes/${toDelete.id}`)
      setToDelete(null)
      showToast('success', 'Đã xoá ghi chú.')
      refreshAll()
    } catch (e) {
      if (e?.response?.status === 404) {
        setToDelete(null)
        showToast('info', 'Ghi chú này đã bị xoá trước đó.')
        refreshAll()
      } else {
        showToast('error', errMessage(e, 'Không xoá được ghi chú.'))
      }
    } finally {
      setDeleting(false)
    }
  }

  const togglePin = async (note) => {
    setBusyId(note.id)
    try {
      const payload = {
        title: note.title,
        content: note.content,
        tags: note.tags || [],
        pinned: !note.pinned,
      }
      const res = await api.put(`/notes/${note.id}`, payload)
      setNotes((prev) => prev.map((n) => (n.id === note.id ? res.data : n)))
      showToast('success', res.data.pinned ? 'Đã ghim ghi chú.' : 'Đã bỏ ghim.')
      loadStats()
      loadNotes(true)
    } catch (e) {
      showToast('error', errMessage(e, 'Không cập nhật được ghim.'))
    } finally {
      setBusyId(null)
    }
  }

  const filtersActive = Boolean(debouncedQ || tagFilter || pinnedFilter !== 'all')
  const clearFilters = () => {
    setQuery('')
    setDebouncedQ('')
    setTagFilter('')
    setPinnedFilter('all')
  }

  return (
    <div className="app">
      <header className="topbar">
        <div className="topbar-inner">
          <div className="brand">
            <span className="brand-logo" aria-hidden="true">
              <IconBook />
            </span>
            <div>
              <h1>Sổ tay ghi chú v2</h1>
              <p>Ghi lại điều quan trọng — đồng bộ trên mọi thiết bị</p>
            </div>
          </div>
          <button type="button" className="btn primary new-btn" onClick={() => setModal({ mode: 'create' })}>
            <IconPlus /> Ghi chú mới
          </button>
        </div>
      </header>

      <main className="container">
        <section className="stats" aria-label="Thống kê nhanh">
          <div className="stat">
            <span className="stat-num">{stats.total}</span>
            <span className="stat-label">Tổng ghi chú</span>
          </div>
          <div className="stat">
            <span className="stat-num">{stats.pinned}</span>
            <span className="stat-label">Đã ghim</span>
          </div>
          <div className="stat">
            <span className="stat-num">{stats.tags?.length || 0}</span>
            <span className="stat-label">Tag đang dùng</span>
          </div>
        </section>

        <section className="toolbar">
          <div className="search">
            <span className="search-icon" aria-hidden="true">
              <IconSearch />
            </span>
            <input
              type="search"
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              placeholder="Tìm theo tiêu đề hoặc nội dung…"
              aria-label="Tìm kiếm ghi chú"
            />
            {refreshing && <span className="spinner small" aria-label="Đang tải" />}
          </div>

          <div className="segmented" role="group" aria-label="Lọc theo ghim">
            <button type="button" className={pinnedFilter === 'all' ? 'active' : ''} onClick={() => setPinnedFilter('all')}>
              Tất cả
            </button>
            <button
              type="button"
              className={pinnedFilter === 'pinned' ? 'active' : ''}
              onClick={() => setPinnedFilter('pinned')}
            >
              <IconPin size={13} /> Đã ghim
            </button>
            <button
              type="button"
              className={pinnedFilter === 'unpinned' ? 'active' : ''}
              onClick={() => setPinnedFilter('unpinned')}
            >
              Chưa ghim
            </button>
          </div>
        </section>

        {stats.tags?.length > 0 && (
          <div className="tagbar" aria-label="Lọc theo tag">
            <button
              type="button"
              className={`tag-chip ${tagFilter === '' ? 'active' : ''}`}
              onClick={() => setTagFilter('')}
            >
              Tất cả tag
            </button>
            {stats.tags.map((t) => (
              <button
                type="button"
                key={t.tag}
                className={`tag-chip ${tagFilter === t.tag ? 'active' : ''}`}
                onClick={() => setTagFilter(tagFilter === t.tag ? '' : t.tag)}
              >
                #{t.tag} <span className="tag-count">{t.count}</span>
              </button>
            ))}
          </div>
        )}

        {error && (
          <div className="error-banner" role="alert">
            <span className="msg">
              <IconAlert /> {error}
            </span>
            <button
              type="button"
              className="btn small"
              onClick={() => {
                loadNotes()
                loadStats()
              }}
            >
              Thử lại
            </button>
          </div>
        )}

        {loading ? (
          <SkeletonGrid />
        ) : notes.length === 0 ? (
          <div className="empty">
            <div className="empty-icon" aria-hidden="true">
              {filtersActive ? <IconSearch size={46} /> : <IconNote size={50} />}
            </div>
            <h2>{filtersActive ? 'Không tìm thấy ghi chú phù hợp' : 'Chưa có ghi chú nào'}</h2>
            <p>
              {filtersActive
                ? 'Thử từ khoá khác hoặc bỏ bộ lọc.'
                : 'Tạo ghi chú đầu tiên để bắt đầu sổ tay của bạn.'}
            </p>
            {filtersActive ? (
              <button type="button" className="btn ghost" onClick={clearFilters}>
                Xoá bộ lọc
              </button>
            ) : (
              <button type="button" className="btn primary" onClick={() => setModal({ mode: 'create' })}>
                <IconPlus /> Tạo ghi chú đầu tiên
              </button>
            )}
          </div>
        ) : (
          <div className="grid">
            {notes.map((n) => (
              <NoteCard
                key={n.id}
                note={n}
                busy={busyId === n.id}
                onEdit={(note) => setModal({ mode: 'edit', note })}
                onDelete={(note) => setToDelete(note)}
                onTogglePin={togglePin}
              />
            ))}
          </div>
        )}

        <footer className="page-foot">
          <span>Sổ tay ghi chú v2 · Go + PostgreSQL + React</span>
          <span className="dot">·</span>
          <span>{notes.length} ghi chú đang hiển thị</span>
        </footer>
      </main>

      {modal && (
        <NoteForm
          note={modal.mode === 'edit' ? modal.note : null}
          onClose={() => setModal(null)}
          onSaved={onSaved}
        />
      )}

      {toDelete && (
        <Modal title="Xoá ghi chú?" onClose={deleting ? () => {} : () => setToDelete(null)}>
          <div className="confirm-body">
            <p>
              Bạn có chắc muốn xoá <strong>“{toDelete.title}”</strong>? Hành động này không thể hoàn tác.
            </p>
            <div className="modal-foot">
              <button type="button" className="btn ghost" onClick={() => setToDelete(null)} disabled={deleting}>
                Huỷ
              </button>
              <button type="button" className="btn danger" onClick={confirmDelete} disabled={deleting}>
                {deleting ? 'Đang xoá…' : 'Xoá ghi chú'}
              </button>
            </div>
          </div>
        </Modal>
      )}

      {toast && (
        <div className={`toast ${toast.type}`} role="status">
          <span className="toast-ic">
            {toast.type === 'error' ? <IconAlert /> : toast.type === 'info' ? <IconInfo /> : <IconCheck />}
          </span>
          {toast.msg}
        </div>
      )}
    </div>
  )
}

export default function App() {
  return (
    <ErrorBoundary>
      <NotesApp />
    </ErrorBoundary>
  )
}
