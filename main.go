package main

import (
	"errors"
	"fmt"
	"os"
	"reflect"
	"strings"

	"github.com/goccy/go-yaml"
	flag "github.com/spf13/pflag"
	"github.com/spf13/viper"
	"resty.dev/v3"
)

func main() {
	genConfig := flag.BoolP("gen-config", "g", false, "生成默认配置文件")
	configName := flag.StringP("config-name", "c", "config.yaml", "读取或生成的配置文件的名字")

	flag.Parse()

	if *genConfig {
		genDefaultConfig(*configName)
		return
	}

	arg := ensureConfigAndLoadParams(*configName)

	resBytes, err := converter(arg.Target, arg.Url, arg.SubconverterUrl)
	if err != nil {
		fmt.Fprintf(os.Stderr, "converter 错误: %v\n", err)
		os.Exit(1)
	}

	// 不清楚这个选项的意义在哪，内容太多不可能打印在控制台的
	switch arg.Custom.GenType {
	case Raw:
	case Patch:
	case PatchAndReplace:
	default:
		fmt.Fprintf(os.Stderr, "无效的生成类型")
		os.Exit(1)
	}

	err = patchConfigThenWriteToFile(arg.WriteToFile.FilePath, resBytes, arg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "patchConfigToFile 错误: %v\n", err)
		os.Exit(1)
	}
}

func ensureConfigAndLoadParams(configFilename string) ArgStruct {
	// 必须是类似于 config.yaml 这种
	configFile := configFilename
	viper.SetConfigFile(configFile)
	viper.SetConfigType("yaml")

	// 读取配置
	if err := viper.ReadInConfig(); err != nil {
		fmt.Fprintf(os.Stderr, "读取配置文件失败: %v\n", err)
		os.Exit(1)
	}

	var arg ArgStruct
	err := viper.Unmarshal(&arg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "viper.Unmarshal失败: %v\n", err)
		os.Exit(1)
	}

	return arg
}

func genDefaultConfig(configFile string) {
	// 创建一个带有空值的配置文件
	arg := ArgStruct{}

	content, err := yaml.Marshal(arg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "生成默认配置内容失败: %v\n", err)
		os.Exit(1)
	}
	err = os.WriteFile(configFile, content, 0644)
	if err != nil {
		fmt.Fprintf(os.Stderr, "创建配置文件失败: %v\n", err)
		os.Exit(1)
	}
	fmt.Fprintf(os.Stderr, "未检测到配置文件，已生成默认配置文件 '%s'，请检查文件配置后重新运行。\n", configFile)
	os.Exit(1)
}

// 修改 converter，处理 defer client.Close() 的错误
func converter(target string, subUrl string, subconverterUrl string) (resBytes []byte, err error) {
	urlArg := subconverterUrl

	client := resty.New()
	defer client.Close()

	res, err := client.R().
		SetQueryParam("target", target).
		SetQueryParam("url", subUrl).
		EnableTrace().
		Get(urlArg)

	if err != nil {
		return nil, err
	}

	if res.String() == "" {
		err = errors.New("empty response")
		return
	}

	// 检测是不是一个有效的yaml
	var y any
	err = yaml.Unmarshal(res.Bytes(), &y)
	if err != nil {
		err = fmt.Errorf("response is not a valid YAML: %v", err)
		return
	}

	resBytes = res.Bytes()

	return
}

// 序列化成字节然后重新反序列化才能构造go的结构体
func replaceSelectGroup(config any, arg ArgStruct) any {

	root := config.(map[string]any)
	proxyGroupNode := root["proxy-groups"]
	marshal, _ := yaml.Marshal(proxyGroupNode)
	var proxyGroup ProxyGroups
	err := yaml.Unmarshal(marshal, &proxyGroup)
	if err != nil {
		panic(err)
	}

	selectGroupSubstr := arg.Custom.SelectGroupSubstr
	replaceName := arg.Custom.ReplaceName

	for i, group := range proxyGroup {
		if strings.Contains(group.Name, selectGroupSubstr) {
			proxyGroup[i].Proxies[0] = replaceName
			break
		}
	}

	root["proxy-groups"] = proxyGroup

	return root
}

// IsAnyFieldZeroValue 使用反射检查结构体是否包含任何零值字段
// 不会递归检查
func IsAnyFieldZeroValue(i interface{}) bool {
	// 获取接口 i 的值
	v := reflect.ValueOf(i)

	// 如果传入的是指针，则获取其指向的实际值
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}

	// 确保传入的是结构体类型
	if v.Kind() != reflect.Struct {
		// 如果不是结构体，可以根据需要返回错误或直接返回 true/false
		return false
	}

	// 遍历结构体的所有字段
	for i := 0; i < v.NumField(); i++ {
		fieldValue := v.Field(i)

		// 使用 IsZero() 检查字段是否为零值
		if fieldValue.IsZero() {
			fmt.Printf("找到零值字段: %s (类型: %s)\n", v.Type().Field(i).Name, fieldValue.Kind())
			return true // 发现一个零值字段，立即返回 true
		}
	}

	// 所有字段都不是零值
	return false
}
