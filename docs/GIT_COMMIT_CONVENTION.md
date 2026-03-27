# Git 提交规范

本项目遵循 [Conventional Commits](https://www.conventionalcommits.org/) 规范。

## 提交格式

```
<type>(<scope>): <subject>

<body>

<footer>
```

### 必填部分

- **type**: 提交类型（必填）
- **subject**: 简短描述（必填，不超过 50 字符）

### 可选部分

- **scope**: 影响范围（可选）
- **body**: 详细描述（可选）
- **footer**: 关联 issue 或 breaking changes（可选）

## Type 类型

| 类型 | 说明 | 示例 |
|------|------|------|
| `feat` | 新功能 | `feat: 添加用户登录功能` |
| `fix` | 修复 bug | `fix: 修复文件上传失败问题` |
| `docs` | 文档更新 | `docs: 更新 API 文档` |
| `style` | 代码格式调整（不影响功能） | `style: 格式化代码缩进` |
| `refactor` | 重构代码 | `refactor: 重构配置加载逻辑` |
| `perf` | 性能优化 | `perf: 优化文件分片算法` |
| `test` | 测试相关 | `test: 添加单元测试` |
| `build` | 构建系统或依赖更新 | `build: 升级 Go 版本到 1.21` |
| `ci` | CI/CD 配置 | `ci: 添加 GitHub Actions 工作流` |
| `chore` | 其他杂项 | `chore: 更新 .gitignore` |
| `revert` | 回滚提交 | `revert: 回滚 feat: 添加用户登录功能` |

## Scope 范围（可选）

指明提交影响的模块或组件：

- `api`: API 接口
- `config`: 配置相关
- `partition`: 分区管理
- `upload`: 上传功能
- `download`: 下载功能
- `docs`: 文档
- `scripts`: 脚本

## 提交示例

### 简单提交
```bash
git commit -m "feat: 添加断点续传功能"
```

### 带 scope 的提交
```bash
git commit -m "fix(upload): 修复大文件上传超时问题"
```

### 完整格式提交
```bash
git commit -m "feat(api): 添加文件校验接口

- 支持 MD5 校验
- 支持 SHA256 校验
- 添加校验失败重试机制

Closes #123"
```

### Breaking Changes
```bash
git commit -m "feat(api): 重构上传接口

BREAKING CHANGE: 上传接口参数格式已变更，需要更新客户端"
```

## 提交规则

1. **type 和 subject 必填**
2. **subject 使用中文，简洁明了**
3. **subject 不超过 50 字符**
4. **subject 结尾不加句号**
5. **body 详细说明改动内容、原因和影响**
6. **一次提交只做一件事**
7. **提交前确保代码可以正常运行**

## 快速参考

```bash
# 新功能
git commit -m "feat: 添加 XXX 功能"

# 修复 bug
git commit -m "fix: 修复 XXX 问题"

# 文档更新
git commit -m "docs: 更新 XXX 文档"

# 代码重构
git commit -m "refactor: 重构 XXX 模块"

# 性能优化
git commit -m "perf: 优化 XXX 性能"

# 测试
git commit -m "test: 添加 XXX 测试"

# 构建/依赖
git commit -m "build: 更新 XXX 依赖"

# 杂项
git commit -m "chore: 更新 XXX 配置"
```

## 工具推荐

- [commitizen](https://github.com/commitizen/cz-cli): 交互式提交工具
- [commitlint](https://github.com/conventional-changelog/commitlint): 提交信息校验工具
- [husky](https://github.com/typicode/husky): Git hooks 工具

## 参考资料

- [Conventional Commits 规范](https://www.conventionalcommits.org/)
- [Angular 提交规范](https://github.com/angular/angular/blob/main/CONTRIBUTING.md#commit)
