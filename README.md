# Suricata Console

Suricata 可视化管控台（开源向）：

- 后端：`server/`，按 **gin-vue-admin** 分层（Router → API → Service → Model）
- 前端：`web/`，基于 **Art Design Pro** 二次开发

## 目录

```text
server/
  api/v1/          # 入参校验、调 service、统一响应
  service/         # 业务逻辑（Docker Suricata / eve / 研判）
  model/           # 结构体
  router/          # 路由分组
  initialize/      # viper/zap/router/suricata 初始化
  middleware/
  global/
  core/
  config.yaml
web/               # Art Design Pro
```

## 本地开发

### 后端

```bash
cd server
go run .
# 默认 :8888
```

### 前端

```bash
cd web
pnpm install --ignore-scripts
pnpm dev
# 默认 :3006，/api 代理到 127.0.0.1:8888
```

默认登录任意账号即可（一期简化鉴权），例如 `admin` / `admin`。

## 已接能力

- 概览：告警趋势、级别统计、热门规则
- 引擎启停（Docker + AF_PACKET IDS）与测试流量
- 告警列表 / 搜索 / 详情备注 / 研判（误报、已处理）
- 规则集更新、规则列表搜索、按 SID 启停（threshold suppress）
- 引擎日志查看
- Art Design Pro 布局 / 主题 / 登录骨架

后续：IPS 阻断策略、多探针。

## License

- 本仓库业务代码：Apache-2.0
- Art Design Pro：MIT（见 `web/LICENSE`）
- Suricata 引擎本身：GPLv2（本项目不修改引擎源码）
