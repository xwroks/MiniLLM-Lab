package main

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"aiguling/pkg/config"

	"github.com/go-sql-driver/mysql"
)

const (
	manualBackupPrefix    = "aiguling-backup-"
	autoBackupPrefix      = "aiguling-auto-backup-"
	autoBackupKeepDefault = 14
)

// createBackupZip 生成一致的数据库快照与脱敏配置，流式写入 zip。
// 数据库与配置都不包含密钥、口令、日志；恢复加密字段依赖 secrets/ 单独备份。
func (a *app) createBackupZip(prefix string) (string, error) {
	if err := a.db.Checkpoint(); err != nil {
		log.Printf("[backup] wal checkpoint 失败: %v", err)
	}
	if err := os.MkdirAll("backups", 0700); err != nil {
		return "", fmt.Errorf("创建备份目录失败: %w", err)
	}
	name := fmt.Sprintf("%s%s.zip", prefix, time.Now().Format("20060102-150405"))
	dest := filepath.Join("backups", name)
	tmp := dest + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return "", fmt.Errorf("创建备份文件失败: %w", err)
	}
	fail := func(cleanupErr error, msg string) (string, error) {
		_ = f.Close()
		_ = os.Remove(tmp)
		if cleanupErr != nil {
			return "", fmt.Errorf("%s: %w", msg, cleanupErr)
		}
		return "", fmt.Errorf("%s", msg)
	}
	zw := zip.NewWriter(f)

	if a.db.IsMySQL() {
		if err := dumpMySQLToZip(zw, a.config().Storage); err != nil {
			_ = zw.Close()
			return fail(err, "备份 MySQL 数据库失败")
		}
	} else {
		dbPath := a.dbPath
		if strings.TrimSpace(dbPath) == "" {
			dbPath = filepath.Join("data", "aiguling.db")
		}
		src, err := os.Open(dbPath)
		if err != nil {
			_ = zw.Close()
			return fail(err, "读取数据库失败")
		}
		fw, err := zw.Create("aiguling.db")
		if err == nil {
			_, err = io.Copy(fw, src)
		}
		_ = src.Close()
		if err != nil {
			_ = zw.Close()
			return fail(err, "备份打包失败")
		}
	}

	bc := a.config()
	bc.LLM.APIKey = ""
	for i := range bc.LLM.Models {
		bc.LLM.Models[i].APIKey = ""
	}
	bc.WebSearch.APIKey = ""
	bc.Notify.Email.Password = ""
	bc.Auth.Password = ""
	bc.Storage.Password = ""
	bc.Storage.DSN = ""
	for i := range bc.Auth.Accounts {
		bc.Auth.Accounts[i].Password = ""
	}
	cfgData, err := json.MarshalIndent(bc, "", "  ")
	if err == nil {
		var cfgWriter io.Writer
		cfgWriter, err = zw.Create("config.json")
		if err == nil {
			_, err = cfgWriter.Write(cfgData)
		}
	}
	if err != nil {
		_ = zw.Close()
		return fail(err, "备份打包失败")
	}
	if err := zw.Close(); err != nil {
		return fail(err, "备份打包失败")
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(tmp)
		return "", fmt.Errorf("备份写入失败: %w", err)
	}
	if err := os.Rename(tmp, dest); err != nil {
		_ = os.Remove(tmp)
		return "", fmt.Errorf("备份落盘失败: %w", err)
	}
	return name, nil
}

// dumpMySQLToZip 调用 mysqldump 以单事务一致快照导出业务库并写入 zip。
func dumpMySQLToZip(zw *zip.Writer, st config.StorageConfig) error {
	host, port, user, pass, dbName := st.Host, st.Port, st.User, st.Password, st.Database
	if strings.TrimSpace(st.DSN) != "" {
		mc, err := mysql.ParseDSN(st.DSN)
		if err != nil {
			return fmt.Errorf("解析 MySQL DSN 失败: %w", err)
		}
		user, pass, dbName = mc.User, mc.Passwd, mc.DBName
		if h, p, err := netSplitHostPort(mc.Addr); err == nil {
			host, port = h, p
		}
	}
	if strings.TrimSpace(host) == "" {
		host = "127.0.0.1"
	}
	if port <= 0 {
		port = 3306
	}
	if strings.TrimSpace(user) == "" {
		user = "root"
	}
	if strings.TrimSpace(dbName) == "" {
		dbName = "aiguling"
	}
	bin := strings.TrimSpace(os.Getenv("AIGULING_MYSQLDUMP"))
	if bin == "" {
		if p, err := exec.LookPath("mysqldump"); err == nil {
			bin = p
		}
	}
	if bin == "" {
		for _, cand := range []string{`D:\App\QAmpp\mysql\bin\mysqldump.exe`, `C:\xampp\mysql\bin\mysqldump.exe`, `C:\Program Files\MySQL\MySQL Server 8.0\bin\mysqldump.exe`} {
			if _, err := os.Stat(cand); err == nil {
				bin = cand
				break
			}
		}
	}
	dumpArgs := []string{
		"--host=" + host,
		"--port=" + strconv.Itoa(port),
		"--user=" + user,
		"--single-transaction",
		"--no-tablespaces",
		"--default-character-set=utf8mb4",
		"--skip-comments",
		dbName,
	}
	var cmd *exec.Cmd
	if bin != "" {
		cmd = exec.Command(bin, dumpArgs...)
	} else if isLocalMySQLHost(host) && dockerAvailable() {
		// 生产环境 MySQL 运行在容器内、宿主机没有 mysqldump 客户端：
		// 通过 docker exec 复用容器内 mysqldump，并用 -e MYSQL_PWD 从环境透传口令，避免出现在命令行参数中。
		container := strings.TrimSpace(os.Getenv("AIGULING_MYSQLDUMP_CONTAINER"))
		if container == "" {
			container = "mysql"
		}
		inner := []string{
			"exec", "-e", "MYSQL_PWD", container, "mysqldump",
			"--host=127.0.0.1", "--port=3306", "--user=" + user,
			"--single-transaction", "--no-tablespaces",
			"--default-character-set=utf8mb4", "--skip-comments", dbName,
		}
		cmd = exec.Command("docker", inner...)
	} else {
		return fmt.Errorf("未找到 mysqldump，请设置 AIGULING_MYSQLDUMP 或确认 Docker 容器 mysql 可执行")
	}
	cmd.Env = append(os.Environ(), "MYSQL_PWD="+pass)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		return err
	}
	fw, err := zw.Create("aiguling.sql")
	if err != nil {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		return err
	}
	_, copyErr := io.Copy(fw, stdout)
	waitErr := cmd.Wait()
	if copyErr != nil {
		return copyErr
	}
	if waitErr != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg != "" {
			return fmt.Errorf("%v: %s", waitErr, msg)
		}
		return waitErr
	}
	return nil
}

// isLocalMySQLHost 判断 MySQL 是否运行在本机/本容器网络，可安全通过本机 Docker 容器内 mysqldump 备份。
func isLocalMySQLHost(host string) bool {
	h := strings.ToLower(strings.TrimSpace(host))
	return h == "" || h == "127.0.0.1" || h == "localhost" || h == "::1"
}

// dockerAvailable 检查 docker CLI 是否存在；实际容器不可用时 dump 命令会返回明确 stderr。
func dockerAvailable() bool {
	_, err := exec.LookPath("docker")
	return err == nil
}

func netSplitHostPort(addr string) (string, int, error) {
	i := strings.LastIndex(addr, ":")
	if i <= 0 {
		return "", 0, fmt.Errorf("invalid addr")
	}
	p, err := strconv.Atoi(addr[i+1:])
	if err != nil {
		return "", 0, err
	}
	return strings.Trim(addr[:i], "[]"), p, nil
}

// fileSHA256 流式计算文件摘要，避免把大备份整体读入内存。
func fileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func autoBackupKeep() int {
	n := autoBackupKeepDefault
	if raw := strings.TrimSpace(os.Getenv("AIGULING_BACKUP_KEEP")); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil {
			n = v
		}
	}
	if n < 1 {
		n = 1
	}
	if n > 365 {
		n = 365
	}
	return n
}

// pruneAutoBackups 只清理自动备份，手工备份保留不动。
func pruneAutoBackups(dir string, keep int) ([]string, error) {
	if keep < 1 {
		keep = 1
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	type item struct {
		name string
		mod  time.Time
	}
	items := make([]item, 0, len(entries))
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasPrefix(name, autoBackupPrefix) || !strings.HasSuffix(strings.ToLower(name), ".zip") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		items = append(items, item{name: name, mod: info.ModTime()})
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].mod.Equal(items[j].mod) {
			return items[i].name > items[j].name
		}
		return items[i].mod.After(items[j].mod)
	})
	var removed []string
	for i := keep; i < len(items); i++ {
		if err := os.Remove(filepath.Join(dir, items[i].name)); err == nil {
			removed = append(removed, items[i].name)
		}
	}
	return removed, nil
}

// backupLoop 每日定时生成自动备份并执行保留策略。
// 可用 AIGULING_AUTO_BACKUP=0 关闭，AIGULING_BACKUP_HOUR 指定小时（0-23），AIGULING_BACKUP_KEEP 指定保留份数。
func (a *app) backupLoop(ctx context.Context) {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("AIGULING_AUTO_BACKUP"))) {
	case "0", "false", "off", "no":
		log.Printf("[自动备份] 已通过 AIGULING_AUTO_BACKUP 关闭")
		return
	}
	hour := 2
	if raw := strings.TrimSpace(os.Getenv("AIGULING_BACKUP_HOUR")); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil && v >= 0 && v <= 23 {
			hour = v
		}
	}
	keep := autoBackupKeep()
	log.Printf("[自动备份] 已启动：每日 %02d:00 生成，保留最近 %d 份", hour, keep)
	for {
		now := time.Now()
		next := time.Date(now.Year(), now.Month(), now.Day(), hour, 0, 0, 0, now.Location())
		if !next.After(now) {
			next = next.Add(24 * time.Hour)
		}
		timer := time.NewTimer(time.Until(next))
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
		name, err := a.createBackupZip(autoBackupPrefix)
		if err != nil {
			log.Printf("[自动备份] 生成失败: %v", err)
			a.recordAudit("system", "自动备份失败", err.Error())
			continue
		}
		removed, pruneErr := pruneAutoBackups("backups", keep)
		if pruneErr != nil {
			log.Printf("[自动备份] 清理旧备份失败: %v", pruneErr)
		}
		log.Printf("[自动备份] 已生成 %s，清理 %d 份旧备份", name, len(removed))
		a.recordAudit("system", "自动备份", fmt.Sprintf("生成 %s，保留最近 %d 份，清理 %d 份", name, keep, len(removed)))
	}
}
