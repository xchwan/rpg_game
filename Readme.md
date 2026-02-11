# RPG Battle System (Golang)

一個以 Golang 實作的回合制 RPG 對戰系統。

本專案展示：

- Clean Architecture 分層設計
- State Pattern（角色狀態機制）
- Template Method（AI / Human Selector）
- Command Pattern (角色行動機制)
- 可擴充技能系統
- Docker 化開發流程
- Golden Test 驗證輸出

---

# 🎮 遊戲規則說明

## 戰鬥結構

兩方軍隊：

- T1（玩家方）
- T2（敵方）

行動順序：

u1,1 → u1,2 → … → u1,n1 → u2,1 → u2,2 → … → u2,n2

- 僅存活角色會行動
- 每回合所有存活角色依序行動
- 若英雄死亡或一方全滅，戰鬥結束

---

# 🔄 單位行動流程

每回合輪到角色時：

### S1 — 選擇行動

可選：

- BasicAttack
- 自身擁有的技能

若 MP 不足：

- 視為非法行動
- 需重新選擇

---

### S2 — 選擇目標

若：

- 需要 m 個目標
- 候選數量 n > m → 玩家/AI 選擇

若：

- m = 0
- 或 n ≤ m → 系統自動選擇

---

### S3 — 執行行動

1. 扣除 MP
2. 套用效果
3. 更新狀態
4. 檢查戰鬥是否結束

---

# 🧠 狀態系統 (State Pattern)

| 狀態 | 效果 |
|------|------|
| Normal | 無特殊效果 |
| Poisoned | 回合開始扣 30 HP |
| Petrochemical | 本回合無法行動 |
| Cheerup | 每次造成傷害 +50 |

- 每次新狀態會覆寫舊狀態
- 持續 3 回合（含當前）

---

# ⚔ 行動清單

## 基本攻擊

| 名稱 | MP | 目標 | 效果 |
|------|----|------|------|
| BasicAttack | 0 | 1 敵人 | 造成 STR 傷害 |

---

## 技能列表

| 技能 | MP | 目標 | 效果 |
|------|----|------|------|
| Waterball | 50 | 1 敵人 | 120 傷害 |
| Fireball | 50 | 全敵人 | 50 傷害 |
| SelfHealing | 50 | 自己 | +150 HP |
| Petrochemical | 100 | 1 敵人 | 石化 3 回合 |
| Poison | 80 | 1 敵人 | 中毒 3 回合 |
| Summon | 150 | 無 | 召喚 Slime |
| SelfExplosion | 200 | 全場 | 自爆 + 150 傷害 |
| Cheerup | 100 | 3 友軍 | 鼓舞 3 回合 |
| Curse | 100 | 1 敵人 | 死亡觸發回血 |
| OnePunch | 180 | 1 敵人 | 條件式傷害 |

---

## 特殊機制說明

### 🧪 Poison

- 每回合開始扣 30 HP

### 🪨 Petrochemical

- 無法行動

### 🎉 Cheerup

- 每次造成傷害 +50

### 🐸 Summon

- 召喚 Slime（100 HP / 50 STR）
- 當回合即可行動
- Slime 死亡且召喚者存活 → 召喚者 +30 HP

### ☠ Curse

- 被詛咒者死亡時
- 施咒者獲得目標剩餘 MP 等值 HP
- 不同施咒者可疊加
- 相同施咒者不疊加

---

# 🏗 系統架構設計

domain      → 核心模型與介面
battle      → 戰鬥流程控制
unit        → 角色實作
state       → 狀態模式
action      → 行動與效果處理
parser      → 設定檔解析

設計原則：

- Battle 不知道具體技能邏輯
- Action 不知道 UI 細節
- Unit 不依賴具體 Battle 結構（依賴介面）
- 狀態以 Strategy Pattern 抽象

---

# 🐳 開發環境（Docker）

本專案使用 Docker 作為開發環境。

---

## 建立 Docker Image

```bash
make docker-build
```
## 編譯
```
make build
```
## Golden Tests
```
make test-golden
```

# 🧪 測試策略
 - 使用 Golden Test 驗證完整戰鬥輸出
 - 所有技能行為具 deterministic 結果
 - 可擴充技能不影響既有行為
  
# 📌 設計亮點
 - 回合順序可支援動態新增角色（Summon）
 - 死亡即時處理（ApplyEffect 立即檢查）
 - MP 驗證在 Action 層處理
 - 不合法行動會重新選擇
 - 狀態覆寫機制完整
 - Curse 與召喚死亡觸發為事件型處理

# 📎 執行需求
 - Docker
 - GNU Make