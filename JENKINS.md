# Jenkins CI/CD 部署文档

## 一、Jenkins 概念

### 1.1 什么是 Jenkins

Jenkins 是一个开源的持续集成/持续交付（CI/CD）自动化工具，用于自动化构建、测试和部署软件项目。

### 1.2 核心概念

| 概念 | 说明 |
|------|------|
| **Pipeline** | 用 Groovy 编写的流水线脚本（Jenkinsfile），定义构建流程 |
| **Stage** | 流水线中的一个阶段，如 Build、Test、Deploy |
| **Step** | Stage 中的具体操作，如 `sh`、`git`、`echo` |
| **Agent** | 执行流水线任务的节点（Master/Agent 架构） |
| **Workspace** | Agent 上每个 Job 的工作目录，存放检出的代码 |
| **Credential** | 存储密码、密钥等敏感信息，避免明文写在脚本中 |
| **Plugin** | 扩展 Jenkins 功能的插件，如 Git、Docker、Kubernetes |

### 1.3 Pipeline 结构

```groovy
pipeline {
    agent any                    // 在任意可用节点执行
    environment {                // 环境变量
        IMAGE = '10.255.133.215:80/library/bill-app'
        TAG   = "v${env.BUILD_NUMBER}"
    }
    stages {
        stage('Build') {         // 构建阶段
            steps {
                sh 'go build -o bin/app main.go'
            }
        }
        stage('Deploy') {        // 部署阶段
            steps {
                sh 'kubectl apply -f k8s/'
            }
        }
    }
    post {                       // 流水线结束后执行
        always {
            echo 'Pipeline finished'
        }
    }
}
```

### 1.4 CI/CD 流程

```
代码提交 → Jenkins 拉取代码 → 编译构建 → Docker 镜像构建 → 推送 Harbor → 部署 K8s
```

## 二、环境信息

### 2.1 服务器拓扑

| 节点 | IP | 角色 | 已有服务 |
|------|-----|------|----------|
| K8s Master | 10.255.133.213 | K8s 集群、kubectl | bill-app、bill-web、mysql |
| Harbor | 10.255.133.215 | Docker、Harbor 镜像仓库 | Harbor、nginx、redis |
| 本地 | macOS | 开发机 | Go、expect |

### 2.2 部署架构

```
Jenkins (10.255.133.215:8080)
│
├── Docker 构建 & Push → 本机 Harbor (10.255.133.215:80)
│   └── 直接使用宿主机 docker.sock，无需 DinD
│
└── SSH 免密 → 10.255.133.213
    └── kubectl → K8s 集群部署
```

### 2.3 为什么部署在 215

| 对比项 | 部署到 K8s (213) | 部署到 Harbor (215) ✅ |
|--------|-----------------|----------------------|
| Docker 构建 | 需要 SSH 到 215 | 本机直接执行 |
| 推送 Harbor | 远程推送 | localhost，极快 |
| K8s 部署 | 本机直接 kubectl | SSH 免密到 213 |
| SSH/expect 依赖 | 需要 | 不需要 |
| 复杂度 | 高 | 低 |

## 三、部署过程

### 3.1 整体步骤

```
1. 编写 docker-compose.yml
2. 从 213 下载 kubeconfig 并修改 server 地址
3. 上传 docker-compose.yml 和 kubeconfig 到 215
4. 在 215 生成 SSH 密钥，公钥安装到 213（免密登录）
5. 在 215 拉取 Jenkins 镜像并启动容器
6. 验证 Docker、SSH+kubectl、初始密码
```

### 3.2 docker-compose.yml

```yaml
services:
  jenkins:
    image: jenkins/jenkins:lts-jdk17
    container_name: jenkins
    ports:
      - "8080:8080"     # Web UI
      - "50000:50000"   # Agent 通信
    volumes:
      - jenkins_home:/var/jenkins_home                          # Jenkins 数据持久化
      - /var/run/docker.sock:/var/run/docker.sock               # 宿主机 Docker，免 DinD
      - /usr/bin/docker:/usr/bin/docker                          # Docker 客户端
      - /root/.ssh:/root/.ssh                                    # SSH 密钥（免密到 213）
    user: root                                                   # 需要 root 权限操作 docker.sock
volumes:
  jenkins_home:
```

**挂载说明：**

| 挂载项 | 用途 |
|--------|------|
| `jenkins_home` | Docker Volume，持久化 Jenkins 配置、插件、Job 数据 |
| `docker.sock` | 让容器内直接操作宿主机 Docker，构建/推送镜像 |
| `/usr/bin/docker` | Docker CLI 客户端二进制 |
| `/root/.ssh` | SSH 私钥，Pipeline 中 SSH 到 213 执行 kubectl |

### 3.3 完整部署命令

> 以下命令均使用标准 SSH/SCP，手动执行时按提示输入密码即可。

#### 步骤 1：编写 docker-compose.yml

```bash
# 在本地编写 docker-compose.yml（内容见 3.2）
```

#### 步骤 2：从 213 下载 kubeconfig

```bash
scp -o StrictHostKeyChecking=no root@10.255.133.213:/etc/kubernetes/admin.conf ./kubeconfig
```

#### 步骤 3：修改 kubeconfig 中的 server 地址

```bash
# 原始地址是内网 IP，215 访问不到，需要改成 213 的可达 IP
sed 's/192.168.8.37/10.255.133.213/g' kubeconfig > kubeconfig-fixed
```

#### 步骤 4：上传文件到 215

```bash
# 上传 docker-compose.yml
scp -o StrictHostKeyChecking=no docker-compose.yml root@10.255.133.215:/root/jenkins-docker-compose.yml

# 上传 kubeconfig
scp -o StrictHostKeyChecking=no kubeconfig-fixed root@10.255.133.215:/root/kubeconfig
```

#### 步骤 5：在 215 上创建目录并配置文件

```bash
ssh root@10.255.133.215 "mkdir -p /root/.kube /root/jenkins && \
  cp /root/kubeconfig /root/.kube/config && chmod 600 /root/.kube/config && \
  cp /root/jenkins-docker-compose.yml /root/jenkins/docker-compose.yml && \
  echo SETUP_DONE"
```

#### 步骤 6：在 215 上拉取 Jenkins 镜像

```bash
ssh root@10.255.133.215 "docker pull jenkins/jenkins:lts-jdk17 && echo PULL_DONE"
```

#### 步骤 7：在 215 上生成 SSH 密钥

```bash
ssh root@10.255.133.215 "ssh-keygen -t rsa -b 2048 -f /root/.ssh/id_rsa -N ''"
```

#### 步骤 8：下载公钥到本地

```bash
scp -o StrictHostKeyChecking=no root@10.255.133.215:/root/.ssh/id_rsa.pub ./jenkins_pubkey.txt
```

#### 步骤 9：将公钥安装到 213（免密登录）

```bash
# 将 215 的公钥添加到 213 的 authorized_keys
ssh root@10.255.133.213 "mkdir -p /root/.ssh && \
  cat >> /root/.ssh/authorized_keys" < jenkins_pubkey.txt

# 或者一行命令搞定
PUBKEY=$(cat jenkins_pubkey.txt)
ssh root@10.255.133.213 "mkdir -p /root/.ssh && echo '$PUBKEY' >> /root/.ssh/authorized_keys && chmod 600 /root/.ssh/authorized_keys && echo KEY_INSTALLED"
```

#### 步骤 10：上传更新的 docker-compose.yml（含 SSH 挂载）并启动 Jenkins

```bash
# 上传最终版 docker-compose.yml
scp -o StrictHostKeyChecking=no docker-compose.yml root@10.255.133.215:/root/jenkins/docker-compose.yml

# 启动 Jenkins
ssh root@10.255.133.215 "cd /root/jenkins && docker compose down && docker compose up -d && echo RESTARTED"
```

#### 步骤 11：验证全部功能

```bash
# 验证 SSH 免密到 213 + kubectl
ssh root@10.255.133.215 "docker exec jenkins ssh -o StrictHostKeyChecking=no root@10.255.133.213 kubectl -n learn get pods -o wide"

# 获取初始密码
ssh root@10.255.133.215 "docker exec jenkins cat /var/jenkins_home/secrets/initialAdminPassword"

# 验证 Docker
ssh root@10.255.133.215 "docker exec jenkins docker ps"
```

### 3.4 部署中遇到的问题与解决

| 问题 | 原因 | 解决方案 |
|------|------|----------|
| SSH 连接超时 | 本地网络不通/VPN 未连 | 确认网络后重连 |
| kubectl 在容器内 panic | 213 的 kubectl 二进制与容器环境不兼容 | 改用 SSH 免密到 213 执行 kubectl |
| curl 下载 kubectl 太慢 | 直连 dl.k8s.io 速度极低 | 从 213 拷贝（但仍有兼容问题，最终用 SSH 方案） |
| `/usr/bin/kubectl` 变成目录 | curl 部分下载创建了目录 | 删除后重新拷贝 |
| expect 长时间命令卡住 | `docker pull` 等长时间操作 expect 等不到 eof | 改为后台执行或拆分步骤 |

## 四、部署后验证

### 4.1 验证结果

```
# kubectl（通过 SSH 到 213）
NAME                        READY   STATUS    RESTARTS   AGE
bill-app-7d796764f8-hfblf   1/1     Running   0          19h
bill-web-6f486bbb85-rrk46   1/1     Running   0          38h
mysql-0                     1/1     Running   0          6d19h
---K8S_OK---

# 初始密码
35b3fd24884a4432bd0fe6d474739b57
---PASS_OK---

# Docker（宿主机 docker.sock）
NAMES               STATUS
jenkins             Up 22 seconds
nginx               Up 3 days (healthy)
harbor-jobservice   Up 3 days (healthy)
harbor-core         Up 3 days (healthy)
...
---DOCKER_OK---
```

### 4.2 访问信息

| 项目 | 值 |
|------|-----|
| Jenkins UI | http://10.255.133.215:8080 |
| 初始密码 | 35b3fd24884a4432bd0fe6d474739b57 |
| Harbor 仓库 | 10.255.133.215:80 (HTTP) |
| K8s namespace | learn |

## 五、Jenkinsfile（建议）

将现有的手动部署流程自动化为 Jenkins Pipeline：

```groovy
pipeline {
    agent any
    environment {
        HARBOR_ADDR = '10.255.133.215:80'
        IMAGE       = 'library/bill-app'
        TAG         = "v${env.BUILD_NUMBER}"
        K8S_HOST    = 'root@10.255.133.213'
        K8S_NS      = 'learn'
    }
    stages {
        stage('Checkout') {
            steps {
                git '你的仓库地址'
            }
        }
        stage('Docker Build & Push') {
            steps {
                // 本机直接构建，Docker 通过 docker.sock 操作宿主机
                sh "docker build -t ${HARBOR_ADDR}/${IMAGE}:${TAG} ."
                sh "docker push ${HARBOR_ADDR}/${IMAGE}:${TAG}"
            }
        }
        stage('Deploy Backend') {
            steps {
                // SSH 免密到 213 执行 kubectl
                sh "ssh -o StrictHostKeyChecking=no ${K8S_HOST} kubectl -n ${K8S_NS} set image deployment/bill-app bill-app=${HARBOR_ADDR}/${IMAGE}:${TAG}"
                sh "ssh -o StrictHostKeyChecking=no ${K8S_HOST} kubectl -n ${K8S_NS} rollout status deployment/bill-app"
            }
        }
        stage('Update Frontend') {
            steps {
                // 通过 SSH 在 213 上更新 ConfigMap
                sh """
                ssh -o StrictHostKeyChecking=no ${K8S_HOST} 'kubectl -n ${K8S_NS} create configmap bill-web-html \
                  --from-file=web/ --dry-run=client -o yaml | kubectl apply -f -'
                ssh -o StrictHostKeyChecking=no ${K8S_HOST} kubectl -n ${K8S_NS} rollout restart deployment/bill-web
                """
            }
        }
    }
    post {
        success {
            echo "Deploy succeeded: ${HARBOR_ADDR}/${IMAGE}:${TAG}"
        }
        failure {
            echo "Deploy failed!"
        }
    }
}
```

## 六、常用运维命令

```bash
# 查看 Jenkins 容器状态
ssh root@10.255.133.215 "docker ps --filter name=jenkins"

# 查看 Jenkins 日志
ssh root@10.255.133.215 "docker logs jenkins --tail 50"

# 重启 Jenkins
ssh root@10.255.133.215 "cd /root/jenkins && docker compose restart"

# 停止/启动 Jenkins
ssh root@10.255.133.215 "cd /root/jenkins && docker compose down"
ssh root@10.255.133.215 "cd /root/jenkins && docker compose up -d"

# 获取 Jenkins 初始密码
ssh root@10.255.133.215 "docker exec jenkins cat /var/jenkins_home/secrets/initialAdminPassword"

# 验证 SSH 免密到 213
ssh root@10.255.133.215 "docker exec jenkins ssh -o StrictHostKeyChecking=no root@10.255.133.213 kubectl -n learn get pods"

# 验证 Docker 构建
ssh root@10.255.133.215 "docker exec jenkins docker ps"
```

## 七、注意事项

1. **Harbor HTTP 问题**：如果 `docker push` 报 HTTPS 错误，需要在宿主机 `/etc/docker/daemon.json` 中配置 `insecure-registries`：
   ```json
   {
     "insecure-registries": ["10.255.133.215:80"]
   }
   ```
   然后重启 Docker：`systemctl restart docker`

2. **Jenkins 数据备份**：Jenkins 数据存储在 Docker Volume `jenkins_jenkins_home` 中，备份命令：
   ```bash
   ssh root@10.255.133.215 "docker run --rm -v jenkins_jenkins_home:/data -v \$(pwd):/backup alpine tar czf /backup/jenkins-backup.tar.gz -C /data ."
   ```

3. **容器重建后插件丢失**：由于使用了 Docker Volume，`docker compose down` 不会删除 Volume，插件和配置会保留。只有 `docker compose down -v` 才会删除 Volume。

4. **SSH known_hosts**：Jenkins 容器首次 SSH 到 213 时会写入 known_hosts。如果 213 重装系统导致 host key 变化，需要清理：
   ```bash
   ssh root@10.255.133.215 "docker exec jenkins ssh-keygen -R 10.255.133.213"
   ```
