# RPG Battle System (Golang) ⚔️

使用 Golang 實作的回合制 RPG 戰鬥系統，重點在可擴充的行動/狀態機制與可驗證的輸出行為。

## 📌 專案現況

- 核心戰鬥邏輯已完成於 `internal/`。
- 目前主要透過 golden test 驗證戰鬥流程與輸出。
- 本專案不規劃接上 `cmd/rpg/main.go`，避免複雜 `.in` 測資改為 CLI 互動後增加維護成本。

## ✨ 功能重點

- 回合制戰鬥（雙方隊伍輪流行動）
- 狀態系統（Normal / Poisoned / Petrochemical / CheerUp）
- 行動系統（BasicAttack + 10 種技能）
- 關聯事件處理（召喚關係、詛咒關係、死亡觸發）
- AI 與 Human selector（輸入序列 + AI 決策）

## 🗂️ 專案結構

```text
cmd/rpg            # 保留入口（目前不作為主要執行方式）
internal/action    # 行動 handlers
internal/effect    # 效果套用（傷害、MP、狀態、死亡事件）
internal/state     # 狀態行為（State Pattern）
internal/unit      # 單位與選擇器（Human/AI）
internal/battle    # 戰鬥流程控制
internal/parser    # 輸入解析
internal/game      # 遊戲組裝
tests              # golden tests
tests/testdata     # .in / .out 測資
```

## 🔄 戰鬥流程

每位存活角色在輪到自己時會：

1. 顯示當前資訊（HP / MP / STR / State）
2. 套用狀態前置效果（例如中毒扣血）
3. 若可行動，選擇動作並執行
4. 回合結束處理狀態剩餘回合

結束條件：任一方全滅，輸出勝負訊息。

## 🧠 狀態效果

| 狀態 | 效果 |
|---|---|
| Normal | 無特殊效果 |
| Poisoned | 每次輪到該單位時先扣 30 HP |
| Petrochemical | 無法行動 |
| CheerUp | 造成傷害額外 +50 |

補充：
- 新狀態會覆蓋舊狀態。
- 多數狀態技能持續 3 回合。

## 🪄 行動與技能

| 行動 | MP | 目標 | 效果 |
|---|---:|---|---|
| BasicAttack | 0 | 1 名敵人 | 造成 `STR` 傷害 |
| Waterball | 50 | 1 名敵人 | 造成 120 傷害 |
| Fireball | 50 | 全體敵人 | 各造成 50 傷害 |
| SelfHealing | 50 | 自己 | 回復 150 HP |
| Petrochemical | 100 | 1 名敵人 | 石化 3 回合 |
| Poison | 80 | 1 名敵人 | 中毒 3 回合 |
| Summon | 150 | 無 | 召喚 Slime（100 HP / 50 STR） |
| SelfExplosion | 200 | 除自己外全場 | 造成 150 傷害，自己死亡 |
| CheerUp | 100 | 3 名友軍 | 鼓舞 3 回合 |
| Curse | 100 | 1 名敵人 | 施加詛咒關係（目標死亡觸發回血） |
| OnePunch | 180 | 1 名敵人 | 依目標 HP/狀態造成 300、100 或多段 80 傷害 |

## 🧩 特殊事件規則

- `Summon`：建立召喚關係；召喚物死亡且召喚者存活時，召喚者 +30 HP。
- `Curse`：被詛咒目標死亡時，存活的施咒者回復等同目標 MP 的 HP。
- `OnePunch`：
  - 目標 `HP >= 500`：造成 300 傷害（1 hit）。
  - 目標狀態為 `Normal`：造成 100 傷害（1 hit）。
  - 目標狀態為 `Poisoned` 或 `Petrochemical`：最多 3 hit，每 hit 80（目標死亡即停止）。
  - 目標狀態為 `CheerUp`：造成 100 傷害（1 hit），並移除 `CheerUp`。
- 死亡事件在效果套用後即時處理。

## 📝 輸入格式（testdata）

測資格式範例：

```text
#軍隊-1-開始
英雄 500 500 100 水球 火球
#軍隊-1-結束
#軍隊-2-開始
Slime1 200 90 50
#軍隊-2-結束
0
1
0
...
```

說明：
- 單位行：`名稱 HP MP STR [技能...]`
- 技能名稱需使用中文對應字串（例如：`水球`、`火球`、`自我治療`）
- 後續數字為玩家輸入序列（供 Human selector 使用）

## 🛠️ 開發與測試

### ✅ 建議操作順序

```bash
# 1) 建立 Docker 開發環境
make docker-build

# 2) 編譯專案
make build

# 3) 執行 golden tests
make test-golden
```

### 📦 需求

- Docker
- GNU Make

### 🔧 常用指令

```bash
# 建立開發用 image
make docker-build

# 編譯（產生 myapp）
make build

# 執行 golden tests
make test-golden

# 靜態檢查
make staticcheck

# 格式化
make format
```

## 🧪 測試策略

- 以 `tests/testdata/*.in` + `*.out` 進行 golden test。
- 驗證完整戰鬥輸出與技能交互行為，避免回歸。
