# 上游来源与修改记录

| 项目 | 内容 |
| --- | --- |
| 原作者与项目 | [3899/SimAdmin](https://github.com/3899/SimAdmin) 及其贡献者 |
| 原始版本 | [v1.2.5](https://github.com/3899/SimAdmin/releases/tag/v1.2.5) |
| 原始提交 | [df53ef8ca899ea5ebcdd62d70615f09d484e37aa](https://github.com/3899/SimAdmin/commit/df53ef8ca899ea5ebcdd62d70615f09d484e37aa) |
| Git 目录对象 | `0cb60f34d1982030fb4fc7147cac3ebae45d4cf1` |
| 本仓库位置 | [upstream/SimAdmin](upstream/SimAdmin/README.md) |
| 许可 | [上游 GPL v3 全文](upstream/SimAdmin/LICENSE) · [本项目许可证](LICENSE) |

2026-12-27，SimAdmin-E 引入上述提交的完整文件快照，保留文件内容、路径层次、执行位、版权和许可。原版提交历史保留在原仓库。这里没有原项目的其他分支、发行包及历史提交。上游脚本与工作流位于子目录，不作为本项目的自动化任务运行。

同日新增独立 Go 代理、首页流量卡片、流量服务、systemd 单元、测试、文档和 Mac 连接脚本。代理在返回给浏览器的 HTML 中加载扩展脚本，设备上的原版文件保持原样。本扩展由本仓库维护，未声称获得上游官方支持。

## 核对快照

在仓库根目录执行。两个命令输出应相同。

```sh
git fetch --no-tags https://github.com/3899/SimAdmin.git refs/tags/v1.2.5
git rev-parse 'FETCH_HEAD^{tree}'
git rev-parse HEAD:upstream/SimAdmin
```

[原版部署](upstream/SimAdmin/docs/install.md) · [原版运行环境](upstream/SimAdmin/docs/environment.md) · [原版开发说明](upstream/SimAdmin/docs/developer.md) · [原版 API](upstream/SimAdmin/bruno-api/README.md)

升级设备上的 SimAdmin 不会同步本仓库的源码。更新参考快照时请在独立分支核对新版本许可证、接口和页面兼容性，更新本表和测试记录。不要把未验证的版本标为已支持。
