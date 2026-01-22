# Kubernetes Deployment
---

## 一、构建并推送新版本镜像

### 1. 进入容器构建目录

```bash
cd Container
```

### 2. 构建新版本镜像（v2） 并且推到阿里云

```bash
docker build -t my-go-app:v2 .
docker tag my-go-app:v2 registry.cn-hangzhou.aliyuncs.com/myimages_guangzhou/my-go-app:v2
docker push registry.cn-hangzhou.aliyuncs.com/myimages_guangzhou/my-go-app:v2
```

## 二、更新 Deployment 使用新镜像

### 1. 进入 Deployment 配置目录入容器构建目录

```bash
cd ../Deployment
```

### 2. 修改 Deployment YAML 中的镜像版本

```yaml
containers:
  - name: go-app
    image: registry.cn-hangzhou.aliyuncs.com/myimages_guangzhou/my-go-app:v2
```

说明：
只要 Pod 模板发生变化（如 image 变更），Deployment 就会触发一次新的滚动发布。

### 3.滚动更新策略

```yaml
  strategy:
    type: RollingUpdate #逐渐增加新版本的 pod，逐渐减少旧版本的 pod。      另一个参数Recreate: 在新版本的 pod 增加前，先将所有旧版本 pod 删除。
    rollingUpdate:
      maxSurge: 1 #最大峰值，用来指定可以创建的超出期望 Pod 个数的 Pod 数量。
      maxUnavailable: 0 #最大不可用，用来指定更新过程中不可用的 Pod 的个数上限。
```

### 4. 应用 Deployment 配置

```shell
kubectl apply -f go-app-deployment.yaml
```

## 三、观察滚动更新过程

```shell
kubectl rollout status deployment/go-app-deploy
#输出这样的信息说明成功：deployment "go-app-deploy" successfully rolled out，也可以通过kubectl get pods 验证
```

## 四、回滚

### 1.回滚到上一个版本

```yaml
kubectl rollout undo deployment go-app-deploy
```

### 2.查看历史版本 & 回滚到指定版本

```shell
kubectl rollout history deployment go-app-deploy
```

output:

```
deployment.apps/go-app-deploy
REVISION  CHANGE-CAUSE
2         <none>
3         <none>
```

这里REVISION越大代表越新

#### 查看某个版本的详细信息：

```shell
PS D:\project\k8s\Pod> kubectl rollout history deployment go-app-deploy --revision=${version}
```

#### 回滚到指定版本：

```shell
kubectl rollout undo deployment/go-app-deploy --to-revision=${version}
```

## 五、就绪探针和存活探针

### 1.修改代码添加 就绪探针和存活探针

#### main.go:

```
func health(w http.ResponseWriter, r *http.Request) {
    w.WriteHeader(http.StatusOK)
    w.Write([]byte("ok"))
}

func ready(w http.ResponseWriter, r *http.Request) {
    // 现在先假装永远就绪
    w.WriteHeader(http.StatusOK)
}
```

#### go-app-deployment.yaml

```yaml
readinessProbe:
  httpGet:
    port: 3000
    path: /ready
  initialDelaySeconds: 5
  periodSeconds: 5
  failureThreshold: 3
livenessProbe:
  httpGet:
    path: /health
    port: 3000
  initialDelaySeconds: 15
  periodSeconds: 10
  failureThreshold: 3
```
#### 2.打包
```shell
cd ..\Container\
docker build -t my-go-app:probe .
docker tag my-go-app:probe registry.cn-hangzhou.aliyuncs.com/myimages_guangzhou/my-go-app:probe
docker push registry.cn-hangzhou.aliyuncs.com/myimages_guangzhou/my-go-app:probe
```
#### 3.deploy
```yaml
image: registry.cn-hangzhou.aliyuncs.com/myimages_guangzhou/my-go-app:probe
```
```shell
kubectl apply -f .\go-app-deployment.yaml
#new bash 
kubectl get pods -w
```
case:
```shell
NAME                            READY   STATUS    RESTARTS   AGE
go-app                          1/1     Running   0          2d4h
go-app-deploy-f76949c5b-l8nbh   1/1     Running   0          47h
go-app-deploy-f76949c5b-m5gkx   1/1     Running   0          47h
go-app-deploy-f76949c5b-nzqjf   1/1     Running   0          47h
go-app-deploy-f76949c5b-x4msq   1/1     Running   0          47h
go-app-deploy-f76949c5b-zlmjh   1/1     Running   0          47h
go-app-deploy-bfdb84b46-zb2lv   0/1     Pending   0          0s
go-app-deploy-bfdb84b46-zb2lv   0/1     Pending   0          0s
go-app-deploy-bfdb84b46-zb2lv   0/1     ContainerCreating   0          0s
go-app-deploy-bfdb84b46-zb2lv   0/1     Running             0          4s
```
### 探针失败后的处理策略

| 探针        | 失败后 Pod 状态   | 是否重启 | 是否断流量 |
| --------- | ------------ | ---- | ----- |
| Readiness | Running      | ❌ 否  | ✅ 是   |
| Liveness  | Running → 重启 | ✅ 是  | ❌（间接） |
| Startup   | 启动失败         | ✅ 是  | ❌     |
### Readiness异常后自动恢复
当 /ready 再次返回 200： Pod 自动重新加入 Service ，流量自动恢复

