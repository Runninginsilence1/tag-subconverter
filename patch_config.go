package main

import (
	"fmt"

	"github.com/duke-git/lancet/v2/fileutil"
	"github.com/goccy/go-yaml"
)

// 修补config，将某一个节点组的首选节点替换成指定的节点
// 因为所有的修补逻辑都在这，所以模式匹配直接在这里进行
func patchConfig(newConfigContent []byte, arg ArgStruct) ([]byte, error) {
	genType := arg.Custom.GenType
	switch genType {
	case Raw:
		return newConfigContent, nil
	case Patch:
	case PatchAndReplace:
	default:
		return nil, fmt.Errorf("未知的类型: %s", genType)
	}

	fmt.Println("对节点文件的处理措施:", genType.Chinese())

	var newContent map[string]any
	err := yaml.Unmarshal(newConfigContent, &newContent)
	if err != nil {
		return nil, fmt.Errorf("新配置解析失败: %w", err)
	}

	proxies := newContent["proxies"]
	proxyGroups := newContent["proxy-groups"]
	rules := newContent["rules"]

	file := []byte(oldFileContent)
	var config map[string]any
	err = yaml.Unmarshal(file, &config)
	if err != nil {
		return nil, fmt.Errorf("旧配置解析失败: %w", err)
	}
	config["proxies"] = proxies
	config["proxy-groups"] = proxyGroups
	config["rules"] = rules
	var marshal []byte
	if genType == PatchAndReplace {
		// 将指定节点组的第一个节点替换成配置文件中的内容
		d := replaceSelectGroup(config, arg)
		marshal, err = yaml.Marshal(d)
	} else {
		marshal, err = yaml.Marshal(config)
	}
	if err != nil {
		return nil, fmt.Errorf("序列化配置失败: %w", err)
	}
	fmt.Println("获取成功")
	return marshal, nil
}

func patchConfigThenWriteToFile(newFilePath string, newConfigContent []byte, arg ArgStruct) error {
	configBytes, err := patchConfig(newConfigContent, arg)
	if err != nil {
		return err
	}
	return fileutil.WriteBytesToFile(newFilePath, configBytes)
}
