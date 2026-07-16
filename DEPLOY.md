# 政务云账单管理平台 — 部署文档

## 一、架构

```
用户浏览器
    │
    ▼
  Ingress / NodePort
    │
    ▼
  bill-web Pod (nginx)          ← 前端静态文件 + /api/ 反代
    │ /api/* → proxy_pass
    ▼
  bill-app Pod (Go)             ← 纯 API 服务
    │
    ▼
  mysql-svc (Headless)
    │
    ▼
  mysql Pod (StatefulSet+PVC)   ← MySQL 8.0，数据持久化在 PVC
```

| 组件 | 说明 |
|------|------|
| **bill-web** | nginx 托管前端，`/api/` 反代到 bill-app-svc |
| **bill-app** | Go Gin，只提供 `/api/*`，启用 CORS |
| **mysql** | MySQL 8.0 StatefulSet，10Gi PVC 持久化数据 |

---

## 二、环境要求

| 组件 | 版本 |
|------|------|
| Go | 1.26+ |
| Docker | 20.10+ |
| Kubernetes | 1.24+ |
| kubectl | 匹配集群版本 |

---

## 三、本地开发

### 1. 准备 MySQL

```bash
docker run -d --name billapp-mysql \
  -e MYSQL_ROOT_PASSWORD=root123 \
  -e MYSQL_DATABASE=billapp \
  -e MYSQL_USER=billapp \
  -e MYSQL_PASSWORD=billapp123 \
  -p 3306:3306 \
  mysql:8.0
```

### 2. 配置 .env

```bash
APP_PORT=8080
DB_HOST=localhost
DB_PORT=3306
DB_USER=billapp
DB_PASSWORD=billapp123
DB_NAME=billapp
```

### 3. 启动

```bash
# 后端 API
make run
# → http://localhost:8080/api/...

# 前端（另开终端）
cd web && python -m http.server 3000
# → http://localhost:3000
```

> 本地开发时，修改 `web/js/api.js` 中 `BASE` 为 `http://localhost:8080`。

---

## 四、Kubernetes 部署

### 1. 打包前端 ConfigMap

```bash
make web-cm
# 自动生成 k8s/web-html-configmap.yaml
```

### 2. 修改配置

| 文件 | 修改项 |
|------|--------|
| `k8s/secret.yaml` | `DB_PASSWORD`、`DB_ROOT_PASSWORD` 改为实际密码 |
| `k8s/deployment.yaml` | `image` 改为实际镜像仓库地址 |
| `k8s/ingress.yaml` | `host` 改为实际域名 |

### 3. 一键部署

```bash
make k8s
```

等价于按顺序执行：

```bash
# 先起 MySQL（需等待就绪）
kubectl apply -f k8s/mysql/service.yaml
kubectl apply -f k8s/mysql/statefulset.yaml

# 再起应用
kubectl apply -f k8s/configmap.yaml
kubectl apply -f k8s/secret.yaml
kubectl apply -f k8s/web-html-configmap.yaml
kubectl apply -f k8s/nginx-configmap.yaml
kubectl apply -f k8s/deployment.yaml
kubectl apply -f k8s/service.yaml
kubectl apply -f k8s/web-deployment.yaml
kubectl apply -f k8s/web-service.yaml
kubectl apply -f k8s/ingress.yaml
```

### 4. 等待 MySQL 就绪

```bash
kubectl wait --for=condition=ready pod/mysql-0 --timeout=120s
```

> Go 应用会自动连接 `mysql-svc` 并执行 GORM AutoMigrate 建表。如果 MySQL 还没就绪，应用 Pod 会 CrashLoopBackOff，等 MySQL 起来后自动恢复。

### 5. 验证

```bash
# Pod 状态
kubectl get pods
# NAME                        READY
# mysql-0                     1/1
# bill-app-xxxxxxxxxx-xxxxx   1/1
# bill-web-xxxxxxxxxx-xxxxx   1/1

# 本地测试
kubectl port-forward svc/bill-web-svc 8080:80
# → http://localhost:8080

# API 健康检查
kubectl port-forward svc/bill-app-svc 8090:80
curl http://localhost:8090/api/dashboard
```

---

## 五、K8s 配置清单

| 文件 | 作用 |
|------|------|
| `mysql/service.yaml` | MySQL Headless Service |
| `mysql/statefulset.yaml` | MySQL 8.0 StatefulSet + 10Gi PVC |
| `configmap.yaml` | 后端非敏感环境变量（DB_HOST=mysql-svc） |
| `secret.yaml` | MySQL 用户密码 + root 密码 |
| `deployment.yaml` | Go API Deployment + 健康检查 + 资源限制 |
| `service.yaml` | Go API ClusterIP Service |
| `web-html-configmap.yaml` | 前端静态文件（make web-cm 自动生成） |
| `nginx-configmap.yaml` | nginx 配置：静态文件 + /api/ 反代 |
| `web-deployment.yaml` | nginx 前端 Deployment |
| `web-service.yaml` | nginx 前端 ClusterIP Service |
| `ingress.yaml` | 统一入口域名 |

---

## 六、更新流程

### 更新后端

```bash
make docker-push
kubectl set image deployment/bill-app bill-app=<仓库>/bill-app:v1.x
kubectl rollout status deployment/bill-app
```

### 更新前端

```bash
make web-cm
kubectl apply -f k8s/web-html-configmap.yaml
kubectl rollout restart deployment/bill-web
```

### 回滚

```bash
kubectl rollout undo deployment/bill-app
kubectl rollout undo deployment/bill-web
```

---

## 七、运维操作

### MySQL 数据备份

```bash
kubectl exec mysql-0 -- mysqldump -u root -proot123 billapp > backup-$(date +%F).sql
```

### MySQL 数据恢复

```bash
cat backup.sql | kubectl exec -i mysql-0 -- mysql -u root -proot123 billapp
```

### 应用层 JSON 备份

```bash
curl http://billapp.example.com/api/backup/export -o backup.json
```

### 查看日志

```bash
kubectl logs -f deployment/bill-app    # 后端
kubectl logs -f deployment/bill-web    # nginx
kubectl logs -f mysql-0                # MySQL
```

### 扩容

```bash
# 前后端无状态，直接加副本
kubectl scale deployment/bill-app --replicas=2
kubectl scale deployment/bill-web --replicas=2
# MySQL 不建议简单扩副本，需主从方案
```

---

## 八、常见问题

### bill-app Pod CrashLoopBackOff

MySQL 还没就绪，应用连不上数据库。等 MySQL Pod Running 后自动恢复：

```bash
kubectl logs bill-app-xxx  # 确认是 connection refused
kubectl get pod mysql-0    # 等 1/1 Running
```

### 页面打开空白

前端 ConfigMap 没创建或缺失 index.html：

```bash
kubectl get configmap bill-web-html -o yaml | grep index.html
```

### API 返回 502

nginx 反代到 bill-app-svc 失败，检查后端 Service 和 Pod：

```bash
kubectl get svc bill-app-svc
kubectl get pods -l app=bill-app
```

### MySQL 密码错误

确认 Secret 中的密码与 StatefulSet 引用的一致：

```bash
kubectl get secret bill-app-secret -o yaml
```