"""控制台数据库迁移。"""

MIGRATIONS: tuple[tuple[int, str], ...] = (
    (
        1,
        """
        CREATE TABLE IF NOT EXISTS schema_migrations (
            version INTEGER PRIMARY KEY,
            applied_at TEXT NOT NULL
        );
        CREATE TABLE IF NOT EXISTS tasks (
            id TEXT PRIMARY KEY,
            type TEXT NOT NULL,
            display_name TEXT NOT NULL,
            state TEXT NOT NULL,
            resource_class TEXT NOT NULL,
            spec_json TEXT NOT NULL,
            run_id TEXT,
            idempotency_key TEXT NOT NULL UNIQUE,
            created_at TEXT NOT NULL,
            updated_at TEXT NOT NULL
        );
        CREATE TABLE IF NOT EXISTS task_attempts (
            id TEXT PRIMARY KEY,
            task_id TEXT NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
            attempt_no INTEGER NOT NULL,
            pid INTEGER,
            process_identity TEXT,
            started_at TEXT,
            ended_at TEXT,
            exit_code INTEGER,
            result_json TEXT,
            UNIQUE(task_id, attempt_no)
        );
        CREATE TABLE IF NOT EXISTS task_actions (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            task_id TEXT NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
            attempt_id TEXT REFERENCES task_attempts(id) ON DELETE SET NULL,
            action TEXT NOT NULL,
            revision INTEGER NOT NULL,
            requested_at TEXT NOT NULL,
            applied_at TEXT,
            outcome TEXT,
            UNIQUE(task_id, revision)
        );
        CREATE TABLE IF NOT EXISTS events (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            task_id TEXT NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
            attempt_id TEXT NOT NULL REFERENCES task_attempts(id) ON DELETE CASCADE,
            sequence INTEGER NOT NULL,
            event_type TEXT NOT NULL,
            level TEXT NOT NULL,
            occurred_at TEXT NOT NULL,
            payload_json TEXT NOT NULL,
            UNIQUE(attempt_id, sequence)
        );
        CREATE TABLE IF NOT EXISTS artifact_index (
            id TEXT PRIMARY KEY,
            task_id TEXT REFERENCES tasks(id) ON DELETE SET NULL,
            kind TEXT NOT NULL,
            canonical_path TEXT NOT NULL UNIQUE,
            fingerprint TEXT,
            metadata_json TEXT NOT NULL,
            observed_at TEXT NOT NULL
        );
        CREATE TABLE IF NOT EXISTS telemetry_rollups (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            scope TEXT NOT NULL,
            scope_id TEXT NOT NULL,
            bucket_start TEXT NOT NULL,
            metrics_json TEXT NOT NULL,
            UNIQUE(scope, scope_id, bucket_start)
        );
        CREATE TABLE IF NOT EXISTS alerts (
            id TEXT PRIMARY KEY,
            task_id TEXT REFERENCES tasks(id) ON DELETE SET NULL,
            code TEXT NOT NULL,
            severity TEXT NOT NULL,
            state TEXT NOT NULL,
            first_seen_at TEXT NOT NULL,
            last_seen_at TEXT NOT NULL,
            details_json TEXT NOT NULL
        );
        CREATE TABLE IF NOT EXISTS settings (
            key TEXT PRIMARY KEY,
            value_json TEXT NOT NULL,
            updated_at TEXT NOT NULL
        );
        """,
    ),
    (
        2,
        """
        CREATE TABLE IF NOT EXISTS resource_leases (
            resource_class TEXT PRIMARY KEY,
            task_id TEXT NOT NULL,
            token TEXT NOT NULL UNIQUE,
            acquired_at TEXT NOT NULL
        );
        """,
    ),
    (
        3,
        # 租约加 TTL：worker 崩溃/控制面重启时无人调用 release，
        # 旧 v2 表会把这个类的租约永久占住 → 同类任务全部无法派发（死锁）。
        # v3 引入 expires_at：到期行的租约可以被安全回收；
        # 活跃租约由调度循环周期性续约（ResourceArbiter.renew）。
        """
        DROP TABLE IF EXISTS resource_leases;
        CREATE TABLE resource_leases (
            resource_class TEXT PRIMARY KEY,
            task_id TEXT NOT NULL,
            token TEXT NOT NULL UNIQUE,
            acquired_at TEXT NOT NULL,
            expires_at TEXT NOT NULL
        );
        """,
    ),
)
