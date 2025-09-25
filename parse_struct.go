package main

// 用于配置文件yaml解析的结构体

type ProxyGroups []ProxyGroup

type ProxyGroup struct {
	Name    string   `yaml:"name"`
	Proxies []string `yaml:"proxies"`
	Type    string   `yaml:"type"`
}
