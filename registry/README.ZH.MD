---
title: 注册发现
slug: /examples/registry
keywords: [注册中心, 服务发现, 服务注册, goframe, gsvc, etcd, consul, nacos, polaris, 北极星, zookeeper, file, 微服务, 服务治理, 分布式系统, 示例]
description: 'GoFrame 框架中的服务注册与发现示例集合，全面展示基于 gsvc 抽象接口集成多种主流注册中心方案的用法，涵盖 Etcd、Consul、Nacos、北极星 Polaris、ZooKeeper（contrib/registry/zookeeper）以及基于本地文件的 File 注册中心。包含 HTTP 与 gRPC 服务的自动注册、服务发现与变更监听、负载均衡集成及 v2.10.x 推荐配置实践。'
hide_title: true
sidebar_position: 4
---

# 注册发现示例

## 介绍

本分类包含 `GoFrame` 框架中基于 `gsvc` 抽象接口实现的服务注册与发现示例代码，覆盖以下 `6` 种官方注册中心适配组件（`contrib/registry/*`）：

| 注册中心 | 官方适配模块 | 常用初始化入口 | 适用场景 |
| --- | --- | --- | --- |
| `Etcd` | `github.com/gogf/gf/contrib/registry/etcd/v2` | `etcd.New` / `etcd.NewWithClient` | 云原生微服务、Kubernetes 生态、高可用分布式键值存储 |
| `Consul` | `github.com/gogf/gf/contrib/registry/consul/v2` | `consul.New` | 多数据中心服务网格、内置健康检查 |
| `Nacos` | `github.com/gogf/gf/contrib/registry/nacos/v2` | `nacos.New` / `nacos.NewWithConfig` / `nacos.NewWithClient` | 阿里云及企业级微服务注册与配置一体化管理 |
| `Polaris` | `github.com/gogf/gf/contrib/registry/polaris/v2` | `polaris.New` / `polaris.NewWithConfig` | 腾讯北极星服务治理、限流熔断与动态路由 |
| `ZooKeeper` | `github.com/gogf/gf/contrib/registry/zookeeper/v2` | `zookeeper.New`（支持 `zookeeper.WithRootPath`、`zookeeper.WithDigestACL`） | 已有 `ZooKeeper` 集群基础设施的分布式系统（新增 `zookeeper` 示例） |
| `File` | `github.com/gogf/gf/contrib/registry/file/v2` | `file.New` | 本地开发调试、单机测试环境 |

## 注意事项

1. 运行示例建议使用 `Go 1.25.0` 或更高版本，以及 `GoFrame v2.10.6` 或更高版本。
2. 示例代码主要用于演示与快速上手，生产环境使用时请根据实际集群拓扑、鉴权配置与高可用需求进行调整。

:::tip
在 `GoFrame v2.10.x` 中使用 `contrib/registry/nacos` 时，推荐通过 `nacos.NewWithConfig` 或 `nacos.NewWithClient` 传入选项函数 `nacos.WithClusterName`、`nacos.WithGroupName`、`nacos.WithDefaultEndpoint`、`nacos.WithDefaultMetadata` 进行配置，以替代已标记为 `Deprecated` 的并发不安全 Setter 方法（`SetClusterName`、`SetGroupName`、`SetDefaultEndpoint`、`SetDefaultMetadata`）。
:::

## 示例列表

import DocCardList from '@theme/DocCardList';

<DocCardList />
