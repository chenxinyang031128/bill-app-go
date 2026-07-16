# 服务器登录方式

## K8s 主节点 (10.255.133.213)

- **用户名:** root
- **密码:** KINGsoft@2026
- **用途:** 操作 K8s 集群（查看 Pod、日志、更新部署、操作 MySQL）
- **登录命令:**
```bash
expect -c '
set timeout 15
spawn ssh -o StrictHostKeyChecking=no root@10.255.133.213 "kubectl -n learn get pods -o wide"
expect {
  "password:" { send "KINGsoft@2026\r"; exp_continue }
  eof
}'
```

## Harbor 镜像仓库 (10.255.133.215)

- **用户名:** root
- **密码:** @Cxy20031128
- **用途:** 构建 Docker 镜像、推送到 Harbor 仓库（HTTP，端口 80）
- **登录命令:**
```bash
expect -c '
set timeout 15
spawn ssh -o StrictHostKeyChecking=no root@10.255.133.215 "docker images"
expect {
  "password:" { send "@Cxy20031128\r"; exp_continue }
  eof
}'
```

## 注意事项

- 两台不是同一台服务器，K8s 在 213，Harbor 在 215
- macOS 自带 `expect`，通过 `expect` 自动输入密码实现非交互式 SSH
- Harbor 仓库地址：`10.255.133.215:80`（HTTP 非 HTTPS）
- K8s namespace：`learn`
- MySQL Pod：`mysql-0`，数据库账号 `billapp / billapp123`，库名 `billapp`

## 部署流程

### 1. 本地打包代码
```bash
cd /Users/chenxinyang/Desktop/学习/go/bill-app-go
tar czf /tmp/bill-app-go.tar.gz --exclude='.DS_Store' --exclude='web-test' --exclude='bin' --exclude='.git' .
```

### 2. 上传到 Harbor 服务器并构建镜像
```bash
expect -c '
set timeout 60
spawn scp -o StrictHostKeyChecking=no /tmp/bill-app-go.tar.gz root@10.255.133.215:/root/
expect {
  "password:" { send "@Cxy20031128\r"; exp_continue }
  eof
}'

expect -c '
set timeout 300
spawn ssh -o StrictHostKeyChecking=no root@10.255.133.215 "cd /root/bill-app-build && rm -rf * && tar xzf /root/bill-app-go.tar.gz && docker build -t 10.255.133.215:80/library/bill-app:v4 . 2>&1 && echo BUILD_OK"
expect {
  "password:" { send "@Cxy20031128\r"; exp_continue }
  eof
}'
```

### 3. 推送镜像到 Harbor
```bash
expect -c '
set timeout 120
spawn ssh -o StrictHostKeyChecking=no root@10.255.133.215 "docker push 10.255.133.215:80/library/bill-app:v4 2>&1 && echo PUSH_OK"
expect {
  "password:" { send "@Cxy20031128\r"; exp_continue }
  eof
}'
```

### 4. 更新 K8s 部署
```bash
expect -c '
set timeout 60
spawn ssh -o StrictHostKeyChecking=no root@10.255.133.213 "kubectl -n learn set image deployment/bill-app bill-app=10.255.133.215:80/library/bill-app:v4 && kubectl -n learn rollout status deployment/bill-app 2>&1"
expect {
  "password:" { send "KINGsoft@2026\r"; exp_continue }
  eof
}'
```

### 5. 更新前端（ConfigMap 方式）
```bash
# 打包 web 目录
cd /Users/chenxinyang/Desktop/学习/go/bill-app-go
tar czf /tmp/web.tar.gz --exclude='.DS_Store' -C web .

# 上传到 K8s 主节点
expect -c '
set timeout 60
spawn scp -o StrictHostKeyChecking=no /tmp/web.tar.gz root@10.255.133.213:/tmp/
expect {
  "password:" { send "KINGsoft@2026\r"; exp_continue }
  eof
}'

# 更新 ConfigMap 并重启 bill-web
expect -c '
set timeout 30
spawn ssh -o StrictHostKeyChecking=no root@10.255.133.213 "cd /tmp && rm -rf web-update && mkdir web-update && cd web-update && tar xzf /tmp/web.tar.gz && kubectl -n learn create configmap bill-web-html --from-file=. --dry-run=client -o yaml | kubectl apply -f - && kubectl -n learn rollout restart deployment/bill-web 2>&1"
expect {
  "password:" { send "KINGsoft@2026\r"; exp_continue }
  eof
}'
```

## 常用运维命令

```bash
# 查看 Pod 状态
expect -c 'set timeout 15
spawn ssh -o StrictHostKeyChecking=no root@10.255.133.213 "kubectl -n learn get pods -o wide"
expect { "password:" { send "KINGsoft@2026\r"; exp_continue } eof }'

# 查看后端日志
expect -c 'set timeout 15
spawn ssh -o StrictHostKeyChecking=no root@10.255.133.213 "kubectl -n learn logs deployment/bill-app --tail=50"
expect { "password:" { send "KINGsoft@2026\r"; exp_continue } eof }'

# 查询数据库
expect -c 'set timeout 15
spawn ssh -o StrictHostKeyChecking=no root@10.255.133.213 "echo \"SELECT id,name FROM projects;\" | kubectl -n learn exec -i mysql-0 -- mysql -ubillapp -pbillapp123 billapp --default-character-set=utf8mb4"
expect { "password:" { send "KINGsoft@2026\r"; exp_continue } eof }'
```
