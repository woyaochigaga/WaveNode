# 本地编译、线上运行

在本机项目根目录执行：

```bash
cd /Users/chenjiantao/Documents/project/WaveNode/sub2api
bash deploy/publish-remote.sh root@107.175.50.44 /opt/sub2api ~/.ssh/id_ed25519
```

需要本机 Docker（含 Buildx）运行，以及 SSH、SCP、gzip。服务器需安装 Docker Compose 和 flock（Linux util-linux），并已有运行中的 sub2api、PostgreSQL、Redis。

脚本读取服务器架构，在本机 Docker 内编译前端和 Go 后端，然后上传压缩镜像，服务器只导入并运行。默认版本使用 UTC 时间戳；也可以通过第四个参数指定唯一版本：

```bash
bash deploy/publish-remote.sh root@107.175.50.44 /opt/sub2api ~/.ssh/id_ed25519 release-20261217-01
```

不再执行旧的 rsync --delete 或服务器 docker compose build 命令。生产 Compose 只使用 sub2api:local 镜像；源码构建开发继续使用 deploy/docker-compose.dev.yml。

## 线上影响

- 本地构建和上传期间旧容器继续运行；上传和导入占用网络、磁盘资源。
- 仅替换应用容器，保留 deploy/.env 及数据目录，不重建数据库、Redis。
- 切换期间有短暂停机，正在进行的流式请求可能断开；耗时取决于启动和数据库迁移，不能保证零停机。
- 健康检查默认最多等待 180 秒，失败会尝试恢复原 Compose 和旧镜像，并检查恢复结果。
- 回退不会撤销数据库迁移，涉及迁移的版本应先按现有流程备份数据库。
- 镜像包含当前工作区代码（包括未提交改动），建议发布前提交并验证。
- 成功后删除临时镜像包，但保留新旧 Docker 镜像；请留足本机及服务器磁盘空间。

手工恢复旧版本时，使用脚本输出的 rollback 标签替换下面占位值：

```bash
cd /opt/sub2api
docker tag sub2api:rollback-实际时间戳 sub2api:local
docker compose -f deploy/docker-compose.local.yml up -d --no-deps --no-build --pull never --force-recreate sub2api
```

该脚本用于现有环境更新，不负责首次安装；不会自动清理服务器源码或旧镜像。

cd /Users/chenjiantao/Documents/project/WaveNode/sub2api

bash deploy/publish-remote.sh \
  root@107.175.50.44 \
  /opt/sub2api \
  ~/.ssh/id_ed25519