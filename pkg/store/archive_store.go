package store

import (
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// ArchiveResult 是一次冷数据归档的结果。
type ArchiveResult struct {
	TableName string `json:"table_name"`
	Cutoff    string `json:"cutoff"`
	FilePath  string `json:"file_path"`
	Rows      int64  `json:"rows"`
	Bytes     int64  `json:"bytes"`
	SHA256    string `json:"sha256"`
	Status    string `json:"status"`
}

// ArchiveBatch 是 archive_batches 表中的一条归档记录。
type ArchiveBatch struct {
	ID          int64  `json:"id"`
	TableName   string `json:"table_name"`
	Cutoff      string `json:"cutoff"`
	FilePath    string `json:"file_path"`
	Rows        int64  `json:"rows"`
	Bytes       int64  `json:"bytes"`
	SHA256      string `json:"sha256"`
	Status      string `json:"status"`
	CreatedAt   string `json:"created_at"`
	CompletedAt string `json:"completed_at"`
}

type archivedSnapshotRow struct {
	Date      string  `json:"date"`
	Code      string  `json:"code"`
	Name      string  `json:"name"`
	Close     float64 `json:"close"`
	PrevClose float64 `json:"prev_close"`
	Pct       float64 `json:"pct"`
	Amount    float64 `json:"amount"`
	TotalCap  float64 `json:"total_cap"`
	FloatCap  float64 `json:"float_cap"`
	Turnover  float64 `json:"turnover"`
	PE        float64 `json:"pe"`
	Industry  string  `json:"industry"`
}

// ArchiveMarketSnapshotsBefore 将 cutoff 之前的市场快照导出为 gzip JSONL、记录 SHA256 与元数据，
// 校验落盘成功后才从热表删除。任何一步失败都不会删除热数据。
func (d *DB) ArchiveMarketSnapshotsBefore(cutoff, archiveDir string) (ArchiveResult, error) {
	cutoff = strings.TrimSpace(cutoff)
	if cutoff == "" {
		return ArchiveResult{}, fmt.Errorf("archive cutoff is empty")
	}
	if strings.TrimSpace(archiveDir) == "" {
		archiveDir = strings.TrimSpace(os.Getenv("AIGULING_ARCHIVE_DIR"))
	}
	if archiveDir == "" {
		archiveDir = filepath.Join("data", "archive")
	}
	res := ArchiveResult{TableName: "market_snapshots", Cutoff: cutoff, Status: "empty"}

	rows, err := d.db.Query(`SELECT trade_date,code,name,close,prev_close,pct,amount,total_cap,float_cap,turnover,pe,industry
		FROM market_daily WHERE trade_date<? AND (prev_close<>0 OR total_cap<>0 OR float_cap<>0 OR turnover<>0 OR pe<>0 OR industry<>'') ORDER BY trade_date, code`, cutoff)
	if err != nil {
		return res, err
	}

	subDir := filepath.Join(archiveDir, "market_snapshots")
	if err := os.MkdirAll(subDir, 0o755); err != nil {
		_ = rows.Close()
		return res, err
	}
	now := time.Now()
	relPath := filepath.ToSlash(filepath.Join("market_snapshots",
		fmt.Sprintf("market_snapshots_before_%s_%s.jsonl.gz", strings.ReplaceAll(cutoff, "-", ""), now.Format("20060102_150405"))))
	finalPath := filepath.Join(archiveDir, filepath.FromSlash(relPath))
	tmpPath := finalPath + ".tmp"

	f, err := os.OpenFile(tmpPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		_ = rows.Close()
		return res, err
	}
	hasher := sha256.New()
	gz := gzip.NewWriter(io.MultiWriter(f, hasher))
	enc := json.NewEncoder(gz)
	var count int64
	scanErr := func() error {
		defer rows.Close()
		for rows.Next() {
			var r archivedSnapshotRow
			if err := rows.Scan(&r.Date, &r.Code, &r.Name, &r.Close, &r.PrevClose, &r.Pct, &r.Amount,
				&r.TotalCap, &r.FloatCap, &r.Turnover, &r.PE, &r.Industry); err != nil {
				return err
			}
			if err := enc.Encode(r); err != nil {
				return err
			}
			count++
		}
		return rows.Err()
	}()
	if scanErr != nil || count == 0 {
		_ = gz.Close()
		_ = f.Close()
		_ = os.Remove(tmpPath)
		if scanErr != nil {
			return res, scanErr
		}
		return res, nil
	}
	if err := gz.Close(); err != nil {
		_ = f.Close()
		_ = os.Remove(tmpPath)
		return res, err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		_ = os.Remove(tmpPath)
		return res, err
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return res, err
	}
	if err := os.Rename(tmpPath, finalPath); err != nil {
		_ = os.Remove(tmpPath)
		return res, err
	}
	info, err := os.Stat(finalPath)
	if err != nil {
		return res, err
	}
	digest := hex.EncodeToString(hasher.Sum(nil))
	createdAt := now.Format(time.RFC3339)
	batch := ArchiveBatch{TableName: "market_snapshots", Cutoff: cutoff, FilePath: relPath, Rows: count, Bytes: info.Size(),
		SHA256: digest, Status: "exported", CreatedAt: createdAt}
	batchJSON, _ := json.Marshal(batch)
	ins, err := d.db.Exec(`INSERT INTO events(namespace,kind,status,title,ref_type,detail,rows_affected,payload_json,created_at,updated_at)
		VALUES('admin','archive_batch','exported',?,?,?,?,?,?,?)`,
		batch.TableName, cutoff, relPath, count, string(batchJSON), createdAt, createdAt)
	if err != nil {
		_ = os.Remove(finalPath)
		return res, err
	}
	batchID, _ := ins.LastInsertId()

	delRes, err := d.db.Exec(`DELETE FROM market_daily WHERE trade_date<? AND (prev_close<>0 OR total_cap<>0 OR float_cap<>0 OR turnover<>0 OR pe<>0 OR industry<>'')`, cutoff)
	if err != nil {
		return res, fmt.Errorf("archive saved but hot delete failed: %w", err)
	}
	deleted, _ := delRes.RowsAffected()
	completedAt := time.Now().Format(time.RFC3339)
	batch.ID = batchID
	batch.Status = "deleted"
	batch.Rows = deleted
	batch.CompletedAt = completedAt
	batchJSON, _ = json.Marshal(batch)
	_, _ = d.db.Exec(`UPDATE events SET status='deleted', closed_at=?, updated_at=?, rows_affected=?, payload_json=? WHERE namespace='admin' AND id=? AND kind='archive_batch'`,
		completedAt, completedAt, deleted, string(batchJSON), batchID)
	return ArchiveResult{
		TableName: "market_snapshots", Cutoff: cutoff, FilePath: relPath,
		Rows: deleted, Bytes: info.Size(), SHA256: digest, Status: "deleted",
	}, nil
}

// RecentArchiveBatches 返回最近 limit 条归档记录。
func (d *DB) RecentArchiveBatches(limit int) []ArchiveBatch {
	if limit <= 0 || limit > 100 {
		limit = 10
	}
	rows, err := d.db.Query(`SELECT id,status,COALESCE(created_at,''),COALESCE(closed_at,''),COALESCE(payload_json,'{}')
		FROM events WHERE namespace='admin' AND kind='archive_batch' ORDER BY id DESC LIMIT ?`, limit)
	if err != nil {
		return nil
	}
	defer rows.Close()
	out := make([]ArchiveBatch, 0, limit)
	for rows.Next() {
		var id int64
		var status, createdAt, completedAt, raw string
		if err := rows.Scan(&id, &status, &createdAt, &completedAt, &raw); err != nil {
			continue
		}
		var b ArchiveBatch
		_ = json.Unmarshal([]byte(raw), &b)
		b.ID = id
		b.Status = status
		if createdAt != "" {
			b.CreatedAt = createdAt
		}
		if completedAt != "" {
			b.CompletedAt = completedAt
		}
		out = append(out, b)
	}
	return out
}
