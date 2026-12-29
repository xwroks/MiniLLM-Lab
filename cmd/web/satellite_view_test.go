package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"aiguling/pkg/config"
	"aiguling/pkg/store"
)

func TestSatelliteParamViewReadOnly(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.AI.Strategy = "swing_v1"
	v := buildSatelliteParamView(cfg)
	if v.Enabled {
		t.Fatal("非 t1_rotation_v2 策略不应标记卫星仓启用")
	}
	if v.MaxWeightPct != 5 || v.MaxPositions != 2 {
		t.Fatalf("卫星仓硬顶异常: %+v", v)
	}
	if v.ParamAIWritable {
		t.Fatal("卫星仓不得被参数AI写入")
	}
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	for _, key := range []string{`"max_weight_pct":5`, `"max_positions":2`, `"param_ai_writable":false`} {
		if !strings.Contains(s, key) {
			t.Fatalf("只读视图缺少 %s: %s", key, s)
		}
	}

	cfg.AI.Strategy = "t1_rotation_v2"
	v = buildSatelliteParamView(cfg)
	if !v.Enabled || v.MinEV2Pct != -0.5 || v.MinScore != 45 || v.MinTicket != 1000 {
		t.Fatalf("t1_rotation_v2 卫星仓参数异常: %+v", v)
	}
}

func TestHandleConfigIncludesSatelliteTopLevel(t *testing.T) {
	db, err := store.OpenSQLite(filepath.Join(t.TempDir(), "satellite_cfg.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	u, err := db.CreateUser("sat_admin", "h", "s", "管理员", "", "admin")
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.DefaultConfig()
	cfg.AI.Strategy = "t1_rotation_v2"
	a := &app{db: db, uid: u.ID, cfgMu: &sync.RWMutex{}, cfg: &cfg}
	rec := httptest.NewRecorder()
	a.handleConfig(rec, httptest.NewRequest(http.MethodGet, "/api/admin/config", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	sat, ok := out["satellite"].(map[string]any)
	if !ok {
		t.Fatalf("配置响应缺少顶层 satellite: %s", rec.Body.String())
	}
	if sat["max_weight_pct"] != float64(5) || sat["max_positions"] != float64(2) || sat["param_ai_writable"] != false {
		t.Fatalf("satellite 字段异常: %+v", sat)
	}
}
