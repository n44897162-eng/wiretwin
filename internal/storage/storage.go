package storage

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/klauspost/compress/zstd"
	_ "modernc.org/sqlite"

	"github.com/n44897162-eng/wiretwin/internal/model"
)

const BlobChunkSize = 512 * 1024

var (
	ErrNotFound = errors.New("not found")
	ErrClosed   = errors.New("store closed")
)

type Store struct {
	db      *sql.DB
	path    string
	mu      sync.RWMutex
	closed  bool
	writeMu sync.Mutex
	enc     *zstd.Encoder
	dec     *zstd.Decoder
}

func Open(path string) (*Store, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		return nil, err
	}
	dsn := "file:" + filepath.ToSlash(abs) + "?_pragma=busy_timeout(8000)&_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)&_pragma=foreign_keys(1)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(`PRAGMA journal_mode=WAL; PRAGMA synchronous=NORMAL; PRAGMA busy_timeout=8000;`); err != nil {
		db.Close()
		return nil, fmt.Errorf("init sqlite pragmas: %w", err)
	}
	enc, err := zstd.NewWriter(nil, zstd.WithEncoderLevel(zstd.SpeedFastest))
	if err != nil {
		db.Close()
		return nil, err
	}
	dec, err := zstd.NewReader(nil)
	if err != nil {
		enc.Close()
		db.Close()
		return nil, err
	}
	s := &Store{db: db, path: abs, enc: enc, dec: dec}
	if err := s.migrate(); err != nil {
		s.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Path() string { return s.path }
func (s *Store) DB() *sql.DB {
	if s == nil {
		return nil
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.db
}

func (s *Store) migrate() error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS sessions (
			id TEXT PRIMARY KEY, name TEXT NOT NULL, source TEXT NOT NULL DEFAULT '',
			created_at INTEGER NOT NULL, updated_at INTEGER NOT NULL, meta_json TEXT NOT NULL DEFAULT '{}')`,
		`CREATE TABLE IF NOT EXISTS blobs (
			hash TEXT PRIMARY KEY, size INTEGER NOT NULL, chunks INTEGER NOT NULL, created_at INTEGER NOT NULL)`,
		`CREATE TABLE IF NOT EXISTS blob_chunks (
			hash TEXT NOT NULL, seq INTEGER NOT NULL, raw_size INTEGER NOT NULL, codec TEXT NOT NULL,
			data BLOB NOT NULL, PRIMARY KEY(hash, seq))`,
		`CREATE TABLE IF NOT EXISTS exchanges (
			id INTEGER PRIMARY KEY AUTOINCREMENT, session_id TEXT NOT NULL, seq INTEGER NOT NULL,
			method TEXT NOT NULL, scheme TEXT NOT NULL DEFAULT '', host TEXT NOT NULL DEFAULT '',
			path TEXT NOT NULL, query TEXT NOT NULL DEFAULT '', url TEXT NOT NULL DEFAULT '',
			template TEXT NOT NULL DEFAULT '', graphql_op TEXT NOT NULL DEFAULT '', graphql_hash TEXT NOT NULL DEFAULT '',
			protocol TEXT NOT NULL DEFAULT 'http', status INTEGER NOT NULL DEFAULT 0, error TEXT NOT NULL DEFAULT '',
			request_headers TEXT NOT NULL DEFAULT '{}', response_headers TEXT NOT NULL DEFAULT '{}', trailers TEXT NOT NULL DEFAULT '{}',
			request_body_hash TEXT NOT NULL DEFAULT '', response_body_hash TEXT NOT NULL DEFAULT '',
			request_body_size INTEGER NOT NULL DEFAULT 0, response_body_size INTEGER NOT NULL DEFAULT 0,
			request_content_type TEXT NOT NULL DEFAULT '', response_content_type TEXT NOT NULL DEFAULT '',
			started_at_ns INTEGER NOT NULL DEFAULT 0, ttft_ns INTEGER NOT NULL DEFAULT 0, duration_ns INTEGER NOT NULL DEFAULT 0,
			session_key TEXT NOT NULL DEFAULT '', request_preview TEXT NOT NULL DEFAULT '', response_preview TEXT NOT NULL DEFAULT '',
			meta_json TEXT NOT NULL DEFAULT '{}', UNIQUE(session_id, seq))`,
		`CREATE INDEX IF NOT EXISTS idx_exchanges_session ON exchanges(session_id, seq)`,
		`CREATE TABLE IF NOT EXISTS frames (
			id INTEGER PRIMARY KEY AUTOINCREMENT, exchange_id INTEGER NOT NULL, session_id TEXT NOT NULL,
			seq INTEGER NOT NULL, direction TEXT NOT NULL, kind TEXT NOT NULL, offset_us INTEGER NOT NULL DEFAULT 0,
			data_hash TEXT NOT NULL DEFAULT '', data_size INTEGER NOT NULL DEFAULT 0, text TEXT NOT NULL DEFAULT '',
			meta_json TEXT NOT NULL DEFAULT '{}')`,
		`CREATE INDEX IF NOT EXISTS idx_frames_exchange ON frames(exchange_id, seq)`,
		`CREATE TABLE IF NOT EXISTS inferred_endpoints (
			session_id TEXT NOT NULL, key TEXT NOT NULL, method TEXT NOT NULL, template TEXT NOT NULL,
			protocol TEXT NOT NULL, json TEXT NOT NULL, PRIMARY KEY(session_id, key))`,
		`CREATE TABLE IF NOT EXISTS causal_edges (
			session_id TEXT NOT NULL, id TEXT NOT NULL, from_exchange INTEGER NOT NULL, to_exchange INTEGER NOT NULL,
			from_path TEXT NOT NULL, to_path TEXT NOT NULL, json TEXT NOT NULL, PRIMARY KEY(session_id, id))`,
		`CREATE TABLE IF NOT EXISTS noise_rules (
			session_id TEXT NOT NULL, path TEXT NOT NULL, action TEXT NOT NULL, reason TEXT NOT NULL DEFAULT '',
			source TEXT NOT NULL DEFAULT '', created_at INTEGER NOT NULL, PRIMARY KEY(session_id, path))`,
		`CREATE TABLE IF NOT EXISTS analyses (
			session_id TEXT PRIMARY KEY, json TEXT NOT NULL, updated_at INTEGER NOT NULL)`,
	}
	for _, st := range stmts {
		if _, err := s.db.Exec(st); err != nil {
			return fmt.Errorf("migrate: %w", err)
		}
	}
	return nil
}

func randomID(prefix string, n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("%s_%d", prefix, time.Now().UnixNano())
	}
	return prefix + "_" + hex.EncodeToString(b)
}

func (s *Store) Close() error {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed || s.db == nil {
		return nil
	}
	s.closed = true
	s.writeMu.Lock()
	_, _ = s.db.Exec(`PRAGMA wal_checkpoint(TRUNCATE)`)
	err := s.db.Close()
	s.db = nil
	s.writeMu.Unlock()
	if s.enc != nil {
		s.enc.Close()
		s.enc = nil
	}
	if s.dec != nil {
		s.dec.Close()
		s.dec = nil
	}
	return err
}

func (s *Store) Checkpoint() error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed || s.db == nil {
		return ErrClosed
	}
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	_, err := s.db.Exec(`PRAGMA wal_checkpoint(TRUNCATE)`)
	return err
}

func (s *Store) IntegrityCheck() (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed || s.db == nil {
		return "", ErrClosed
	}
	rows, err := s.db.Query(`PRAGMA integrity_check`)
	if err != nil {
		return "", err
	}
	defer rows.Close()
	var msgs []string
	for rows.Next() {
		var m string
		if err := rows.Scan(&m); err != nil {
			return "", err
		}
		msgs = append(msgs, m)
	}
	return strings.Join(msgs, "; "), rows.Err()
}

func (s *Store) CreateSession(name, source string) (*model.Session, error) {
	if name == "" {
		name = "session"
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed || s.db == nil {
		return nil, ErrClosed
	}
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	now := time.Now().UnixMilli()
	sess := &model.Session{ID: randomID("sess", 8), Name: name, Source: source, CreatedAt: now, UpdatedAt: now, Meta: map[string]any{}}
	_, err := s.db.Exec(`INSERT INTO sessions(id,name,source,created_at,updated_at,meta_json) VALUES(?,?,?,?,?,?)`,
		sess.ID, sess.Name, sess.Source, sess.CreatedAt, sess.UpdatedAt, `{}`)
	if err != nil {
		return nil, err
	}
	return sess, nil
}

func (s *Store) getSessionLocked(id string) (*model.Session, error) {
	var sess model.Session
	var meta string
	err := s.db.QueryRow(`SELECT id,name,source,created_at,updated_at,meta_json FROM sessions WHERE id=?`, id).
		Scan(&sess.ID, &sess.Name, &sess.Source, &sess.CreatedAt, &sess.UpdatedAt, &meta)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	sess.Meta = map[string]any{}
	_ = json.Unmarshal([]byte(meta), &sess.Meta)
	return &sess, nil
}

func (s *Store) GetSession(id string) (*model.Session, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed || s.db == nil {
		return nil, ErrClosed
	}
	return s.getSessionLocked(id)
}

func (s *Store) LatestSession() (*model.Session, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed || s.db == nil {
		return nil, ErrClosed
	}
	var id string
	err := s.db.QueryRow(`SELECT id FROM sessions ORDER BY created_at DESC, rowid DESC LIMIT 1`).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return s.getSessionLocked(id)
}

func (s *Store) ListSessions() ([]model.Session, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed || s.db == nil {
		return nil, ErrClosed
	}
	rows, err := s.db.Query(`SELECT id,name,source,created_at,updated_at,meta_json FROM sessions ORDER BY created_at DESC, rowid DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Session
	for rows.Next() {
		var sess model.Session
		var meta string
		if err := rows.Scan(&sess.ID, &sess.Name, &sess.Source, &sess.CreatedAt, &sess.UpdatedAt, &meta); err != nil {
			return nil, err
		}
		sess.Meta = map[string]any{}
		_ = json.Unmarshal([]byte(meta), &sess.Meta)
		out = append(out, sess)
	}
	return out, rows.Err()
}

func (s *Store) UpdateSessionMeta(id string, meta map[string]any) error {
	b, err := json.Marshal(meta)
	if err != nil {
		return err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed || s.db == nil {
		return ErrClosed
	}
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	_, err = s.db.Exec(`UPDATE sessions SET meta_json=?, updated_at=? WHERE id=?`, string(b), time.Now().UnixMilli(), id)
	return err
}

func (s *Store) RenameSession(id, name string) error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed || s.db == nil {
		return ErrClosed
	}
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	_, err := s.db.Exec(`UPDATE sessions SET name=?, updated_at=? WHERE id=?`, name, time.Now().UnixMilli(), id)
	return err
}

func (s *Store) compressChunk(raw []byte) (string, []byte) {
	comp := s.enc.EncodeAll(raw, make([]byte, 0, len(raw)/2+64))
	if len(comp) < len(raw) {
		return "zstd", comp
	}
	return "raw", append([]byte(nil), raw...)
}

func (s *Store) decompressChunk(codec string, data []byte, rawSize int) ([]byte, error) {
	switch codec {
	case "raw":
		return data, nil
	case "zstd":
		out, err := s.dec.DecodeAll(data, make([]byte, 0, rawSize))
		if err != nil {
			return nil, err
		}
		return out, nil
	}
	return nil, fmt.Errorf("unknown blob codec %q", codec)
}

func (s *Store) PutBlobBytes(data []byte) (string, error) {
	sum := sha256.Sum256(data)
	hash := hex.EncodeToString(sum[:])
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed || s.db == nil {
		return "", ErrClosed
	}
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	exists, err := s.blobExistsLocked(hash)
	if err != nil {
		return "", err
	}
	if exists {
		return hash, nil
	}
	tx, err := s.db.Begin()
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	if err := s.putChunksTx(tx, hash, data); err != nil {
		return "", err
	}
	if err := tx.Commit(); err != nil {
		return "", err
	}
	return hash, nil
}

func (s *Store) putChunksTx(tx *sql.Tx, hash string, data []byte) error {
	if _, err := tx.Exec(`INSERT OR IGNORE INTO blobs(hash,size,chunks,created_at) VALUES(?,?,?,?)`,
		hash, len(data), (len(data)+BlobChunkSize-1)/BlobChunkSize, time.Now().UnixMilli()); err != nil {
		return err
	}
	if len(data) == 0 {
		return nil
	}
	seq := 0
	for off := 0; off < len(data); off += BlobChunkSize {
		end := off + BlobChunkSize
		if end > len(data) {
			end = len(data)
		}
		chunk := data[off:end]
		codec, payload := s.compressChunk(chunk)
		if _, err := tx.Exec(`INSERT OR IGNORE INTO blob_chunks(hash,seq,raw_size,codec,data) VALUES(?,?,?,?,?)`,
			hash, seq, len(chunk), codec, payload); err != nil {
			return err
		}
		seq++
	}
	return nil
}

func (s *Store) PutBlobReader(r io.Reader) (string, int64, error) {
	tmp, err := os.CreateTemp("", "wiretwin-cas-*")
	if err != nil {
		return "", 0, err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(tmp, h), r)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return "", 0, err
	}
	hash := hex.EncodeToString(h.Sum(nil))
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed || s.db == nil {
		return "", 0, ErrClosed
	}
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	exists, err := s.blobExistsLocked(hash)
	if err != nil {
		return "", 0, err
	}
	if exists {
		return hash, n, nil
	}
	in, err := os.Open(tmpName)
	if err != nil {
		return "", 0, err
	}
	defer in.Close()
	tx, err := s.db.Begin()
	if err != nil {
		return "", 0, err
	}
	defer tx.Rollback()
	chunks := int((n + BlobChunkSize - 1) / BlobChunkSize)
	if _, err := tx.Exec(`INSERT OR IGNORE INTO blobs(hash,size,chunks,created_at) VALUES(?,?,?,?)`,
		hash, n, chunks, time.Now().UnixMilli()); err != nil {
		return "", 0, err
	}
	buf := make([]byte, BlobChunkSize)
	seq := 0
	for {
		rn, rerr := io.ReadFull(in, buf)
		if rn > 0 {
			codec, payload := s.compressChunk(buf[:rn])
			if _, err := tx.Exec(`INSERT OR IGNORE INTO blob_chunks(hash,seq,raw_size,codec,data) VALUES(?,?,?,?,?)`,
				hash, seq, rn, codec, payload); err != nil {
				return "", 0, err
			}
			seq++
		}
		if rerr == io.EOF || rerr == io.ErrUnexpectedEOF {
			break
		}
		if rerr != nil {
			return "", 0, rerr
		}
	}
	if err := tx.Commit(); err != nil {
		return "", 0, err
	}
	return hash, n, nil
}

func (s *Store) blobExistsLocked(hash string) (bool, error) {
	if hash == "" {
		return false, nil
	}
	var one int
	err := s.db.QueryRow(`SELECT 1 FROM blobs WHERE hash=?`, hash).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func (s *Store) BlobExists(hash string) (bool, error) {
	if hash == "" {
		return false, nil
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed || s.db == nil {
		return false, ErrClosed
	}
	return s.blobExistsLocked(hash)
}

func (s *Store) BlobSize(hash string) (int64, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed || s.db == nil {
		return 0, ErrClosed
	}
	var size int64
	err := s.db.QueryRow(`SELECT size FROM blobs WHERE hash=?`, hash).Scan(&size)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrNotFound
	}
	return size, err
}

func (s *Store) StreamBlob(hash string, w io.Writer) error {
	if hash == "" {
		return nil
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed || s.db == nil {
		return ErrClosed
	}
	rows, err := s.db.Query(`SELECT raw_size,codec,data FROM blob_chunks WHERE hash=? ORDER BY seq`, hash)
	if err != nil {
		return err
	}
	defer rows.Close()
	found := false
	for rows.Next() {
		found = true
		var rawSize int
		var codec string
		var data []byte
		if err := rows.Scan(&rawSize, &codec, &data); err != nil {
			return err
		}
		raw, err := s.decompressChunk(codec, data, rawSize)
		if err != nil {
			return err
		}
		if _, err := w.Write(raw); err != nil {
			return err
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if !found {
		var one int
		err := s.db.QueryRow(`SELECT 1 FROM blobs WHERE hash=?`, hash).Scan(&one)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
	}
	return nil
}

func (s *Store) GetBlob(hash string) ([]byte, error) {
	if hash == "" {
		return nil, nil
	}
	var buf strings.Builder
	if err := s.StreamBlob(hash, &buf); err != nil {
		return nil, err
	}
	return []byte(buf.String()), nil
}

func (s *Store) ReadBlobPrefix(hash string, max int) ([]byte, error) {
	if hash == "" || max <= 0 {
		return nil, nil
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed || s.db == nil {
		return nil, ErrClosed
	}
	rows, err := s.db.Query(`SELECT raw_size,codec,data FROM blob_chunks WHERE hash=? ORDER BY seq`, hash)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]byte, 0, max)
	for rows.Next() && len(out) < max {
		var rawSize int
		var codec string
		var data []byte
		if err := rows.Scan(&rawSize, &codec, &data); err != nil {
			return nil, err
		}
		raw, err := s.decompressChunk(codec, data, rawSize)
		if err != nil {
			return nil, err
		}
		need := max - len(out)
		if need > len(raw) {
			need = len(raw)
		}
		out = append(out, raw[:need]...)
	}
	return out, rows.Err()
}

const exchangeCols = `id,session_id,seq,method,scheme,host,path,query,url,template,graphql_op,graphql_hash,protocol,status,error,
request_headers,response_headers,trailers,request_body_hash,response_body_hash,request_body_size,response_body_size,
request_content_type,response_content_type,started_at_ns,ttft_ns,duration_ns,session_key,request_preview,response_preview,meta_json`

type rowScanner interface {
	Scan(dest ...any) error
}

func scanExchange(sc rowScanner, withFrameCount bool) (*model.Exchange, error) {
	var e model.Exchange
	var reqH, respH, trH, meta string
	dest := []any{&e.ID, &e.SessionID, &e.Seq, &e.Method, &e.Scheme, &e.Host, &e.Path, &e.Query, &e.URL, &e.Template, &e.GraphQLOp, &e.GraphQLHash, &e.Protocol, &e.Status, &e.Error,
		&reqH, &respH, &trH, &e.RequestBodyHash, &e.ResponseBodyHash, &e.RequestBodySize, &e.ResponseBodySize,
		&e.RequestContentType, &e.ResponseContentType, &e.StartedAtNs, &e.TTFTNs, &e.DurationNs, &e.SessionKey, &e.RequestPreview, &e.ResponsePreview, &meta}
	if withFrameCount {
		dest = append(dest, &e.FrameCount)
	}
	if err := sc.Scan(dest...); err != nil {
		return nil, err
	}
	e.RequestHeaders = model.Headers{}
	e.ResponseHeaders = model.Headers{}
	e.Trailers = model.Headers{}
	e.Meta = map[string]any{}
	_ = json.Unmarshal([]byte(reqH), &e.RequestHeaders)
	_ = json.Unmarshal([]byte(respH), &e.ResponseHeaders)
	_ = json.Unmarshal([]byte(trH), &e.Trailers)
	_ = json.Unmarshal([]byte(meta), &e.Meta)
	return &e, nil
}

func (s *Store) CreateExchange(ex *model.Exchange) error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed || s.db == nil {
		return ErrClosed
	}
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if ex.Seq == 0 {
		var maxSeq sql.NullInt64
		if err := tx.QueryRow(`SELECT MAX(seq) FROM exchanges WHERE session_id=?`, ex.SessionID).Scan(&maxSeq); err != nil {
			return err
		}
		ex.Seq = int(maxSeq.Int64) + 1
	}
	reqH, _ := json.Marshal(ex.RequestHeaders)
	respH, _ := json.Marshal(ex.ResponseHeaders)
	trH, _ := json.Marshal(ex.Trailers)
	meta, _ := json.Marshal(ex.Meta)
	res, err := tx.Exec(`INSERT INTO exchanges(session_id,seq,method,scheme,host,path,query,url,template,graphql_op,graphql_hash,protocol,status,error,
		request_headers,response_headers,trailers,request_body_hash,response_body_hash,request_body_size,response_body_size,
		request_content_type,response_content_type,started_at_ns,ttft_ns,duration_ns,session_key,request_preview,response_preview,meta_json)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		ex.SessionID, ex.Seq, ex.Method, ex.Scheme, ex.Host, ex.Path, ex.Query, ex.URL, ex.Template, ex.GraphQLOp, ex.GraphQLHash, ex.Protocol, ex.Status, ex.Error,
		string(reqH), string(respH), string(trH), ex.RequestBodyHash, ex.ResponseBodyHash, ex.RequestBodySize, ex.ResponseBodySize,
		ex.RequestContentType, ex.ResponseContentType, ex.StartedAtNs, ex.TTFTNs, ex.DurationNs, ex.SessionKey, ex.RequestPreview, ex.ResponsePreview, string(meta))
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	ex.ID = id
	for i := range ex.Frames {
		f := &ex.Frames[i]
		f.ExchangeID = id
		fm, _ := json.Marshal(f.Meta)
		fr, err := tx.Exec(`INSERT INTO frames(exchange_id,session_id,seq,direction,kind,offset_us,data_hash,data_size,text,meta_json) VALUES(?,?,?,?,?,?,?,?,?,?)`,
			id, ex.SessionID, i, f.Direction, f.Kind, f.OffsetUs, f.DataHash, f.DataSize, f.Text, string(fm))
		if err != nil {
			return err
		}
		f.ID, _ = fr.LastInsertId()
		f.Seq = i
	}
	ex.FrameCount = len(ex.Frames)
	if err := tx.Commit(); err != nil {
		return err
	}
	return nil
}

func (s *Store) GetExchange(id int64) (*model.Exchange, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed || s.db == nil {
		return nil, ErrClosed
	}
	row := s.db.QueryRow(`SELECT `+exchangeCols+` FROM exchanges WHERE id=?`, id)
	e, err := scanExchange(row, false)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	frames, err := s.getFramesLocked(id)
	if err != nil {
		return nil, err
	}
	e.Frames = frames
	e.FrameCount = len(frames)
	return e, nil
}

func (s *Store) ListExchanges(sessionID string) ([]*model.Exchange, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed || s.db == nil {
		return nil, ErrClosed
	}
	rows, err := s.db.Query(`SELECT `+exchangeCols+`, (SELECT COUNT(*) FROM frames f WHERE f.exchange_id=exchanges.id) FROM exchanges WHERE session_id=? ORDER BY seq ASC`, sessionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.Exchange
	for rows.Next() {
		e, err := scanExchange(rows, true)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (s *Store) getFramesLocked(exchangeID int64) ([]model.Frame, error) {
	rows, err := s.db.Query(`SELECT id,exchange_id,seq,direction,kind,offset_us,data_hash,data_size,text,meta_json FROM frames WHERE exchange_id=? ORDER BY seq ASC`, exchangeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Frame
	for rows.Next() {
		var f model.Frame
		var meta string
		if err := rows.Scan(&f.ID, &f.ExchangeID, &f.Seq, &f.Direction, &f.Kind, &f.OffsetUs, &f.DataHash, &f.DataSize, &f.Text, &meta); err != nil {
			return nil, err
		}
		f.Meta = map[string]any{}
		_ = json.Unmarshal([]byte(meta), &f.Meta)
		out = append(out, f)
	}
	return out, rows.Err()
}

func (s *Store) GetFrames(exchangeID int64) ([]model.Frame, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed || s.db == nil {
		return nil, ErrClosed
	}
	return s.getFramesLocked(exchangeID)
}

func (s *Store) CountExchanges(sessionID string) (int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed || s.db == nil {
		return 0, ErrClosed
	}
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM exchanges WHERE session_id=?`, sessionID).Scan(&n)
	return n, err
}

func (s *Store) SaveAnalysis(a *model.Analysis) error {
	b, err := json.Marshal(a)
	if err != nil {
		return err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed || s.db == nil {
		return ErrClosed
	}
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`INSERT INTO analyses(session_id,json,updated_at) VALUES(?,?,?)
		ON CONFLICT(session_id) DO UPDATE SET json=excluded.json, updated_at=excluded.updated_at`,
		a.SessionID, string(b), time.Now().UnixMilli()); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM inferred_endpoints WHERE session_id=?`, a.SessionID); err != nil {
		return err
	}
	for _, ep := range a.Endpoints {
		eb, _ := json.Marshal(ep)
		if _, err := tx.Exec(`INSERT INTO inferred_endpoints(session_id,key,method,template,protocol,json) VALUES(?,?,?,?,?,?)`,
			a.SessionID, ep.Key, ep.Method, ep.Template, ep.Protocol, string(eb)); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(`DELETE FROM causal_edges WHERE session_id=?`, a.SessionID); err != nil {
		return err
	}
	for _, edge := range a.Edges {
		eb, _ := json.Marshal(edge)
		if _, err := tx.Exec(`INSERT INTO causal_edges(session_id,id,from_exchange,to_exchange,from_path,to_path,json) VALUES(?,?,?,?,?,?,?)`,
			a.SessionID, edge.ID, edge.FromExchange, edge.ToExchange, edge.FromPath, edge.ToPath, string(eb)); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) GetAnalysis(sessionID string) (*model.Analysis, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed || s.db == nil {
		return nil, ErrClosed
	}
	var raw string
	err := s.db.QueryRow(`SELECT json FROM analyses WHERE session_id=?`, sessionID).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var a model.Analysis
	if err := json.Unmarshal([]byte(raw), &a); err != nil {
		return nil, err
	}
	return &a, nil
}

func (s *Store) ListNoiseRules(sessionID string) ([]model.NoiseRule, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed || s.db == nil {
		return nil, ErrClosed
	}
	rows, err := s.db.Query(`SELECT path,action,reason,source,created_at FROM noise_rules WHERE session_id=? ORDER BY path`, sessionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.NoiseRule
	for rows.Next() {
		r := model.NoiseRule{SessionID: sessionID}
		if err := rows.Scan(&r.Path, &r.Action, &r.Reason, &r.Source, &r.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) UpsertNoiseRule(r model.NoiseRule) error {
	if r.Action != model.RuleIgnore && r.Action != model.RuleStrong {
		return fmt.Errorf("invalid noise rule action %q", r.Action)
	}
	if r.Path == "" {
		return errors.New("noise rule path is required")
	}
	if r.CreatedAt == 0 {
		r.CreatedAt = time.Now().UnixMilli()
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed || s.db == nil {
		return ErrClosed
	}
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	_, err := s.db.Exec(`INSERT INTO noise_rules(session_id,path,action,reason,source,created_at) VALUES(?,?,?,?,?,?)
		ON CONFLICT(session_id,path) DO UPDATE SET action=excluded.action, reason=excluded.reason, source=excluded.source, created_at=excluded.created_at`,
		r.SessionID, r.Path, r.Action, r.Reason, r.Source, r.CreatedAt)
	return err
}

func (s *Store) DeleteNoiseRule(sessionID, path string) error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed || s.db == nil {
		return ErrClosed
	}
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	_, err := s.db.Exec(`DELETE FROM noise_rules WHERE session_id=? AND path=?`, sessionID, path)
	return err
}
