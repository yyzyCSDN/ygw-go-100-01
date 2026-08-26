基于 Go 实现的机场跑道助航灯光监控系统项目，一款机场助航设备控制服务，完成跑道/滑行道助航灯光分级调光、顺序闪光、回路故障监测与备用切换管理。

# RunwayLightingControl

RunwayLightingControl 是机场跑道与滑行道助航灯光的集控服务。系统按塔台下发的能见度等级对灯光回路分级调光，支持顺序闪光启动与回路确认，持续探测回路在线状态，主回路故障时自动切换备用回路，现场就地操作期间自动集控让位，所有切换与故障事件写入运行记录。

## 构建

```bash
go build -mod=vendor ./...
```

## 运行

```bash
go run -mod=vendor ./cmd/server -addr 127.0.0.1:8090 -dir ./data
```

启动后访问 http://127.0.0.1:8090/ 打开控制台页面。

## HTTP 接口

- `GET /healthz` 健康检查
- `GET /api/v1/status` 运行概况
- `GET /api/v1/circuits` 回路状态列表
- `POST /api/v1/level` 下发灯光等级（指定回路或全量）
- `POST /api/v1/level/local` 设置就地/自动控制
- `POST /api/v1/flash/start` 启动顺序闪光
- `GET /api/v1/flash/status` 闪光状态
- `POST /api/v1/circuits/report` 上报回路状态
- `POST /api/v1/circuits/recover` 启动恢复
- `GET /api/v1/alarms` 告警与切换记录
- `POST /api/v1/alarms/ack` 确认告警
- `GET /api/v1/records` 运行记录
- `GET /api/v1/report` 记录报告
- `POST /api/v1/records/rotate` 记录轮转
- `POST /api/v1/events` 注入等级事件
- `POST /api/v1/console` 控制台命令
- `GET /api/v1/diag` 诊断信息

## 状态机

- 灯光等级：off -> 1 级 .. 5 级 -> off
- 顺序闪光：idle -> arming -> flashing -> idle
- 回路：online -> fault -> backup -> online
