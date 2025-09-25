package main

type ArgStruct struct {
	WriteToFile     WriteToFile `yaml:"writeToFile"`
	Target          string      `yaml:"target" validate:"required"`          // 目标订阅，从subconverter来
	Url             string      `yaml:"url" validate:"required"`             // 订阅链接
	SubconverterUrl string      `yaml:"subconverterUrl" validate:"required"` // subconverter的api地址
	Custom          Custom      `yaml:"custom"`                              // 自定义配置
}

type Custom struct {
	GenType           GenType `yaml:"genType"`
	SelectGroupSubstr string  `yaml:"selectNodeSubstr"` // 选择代理组的子串
	ReplaceName       string  `yaml:"replaceName"`      // 替换节点名称
}

type GenType string

const (
	Raw             = GenType("raw")
	Patch           = GenType("patch")
	PatchAndReplace = GenType("patch and replace")
)

var genTypeMap = map[GenType]string{
	Raw:             "原始",
	Patch:           "修补文件",
	PatchAndReplace: "修补文件并替换节点",
}

func (g GenType) Chinese() string {
	return genTypeMap[g]
}

// 是否将新的配置写入文件
type WriteToFile struct {
	Enabled  bool   `yaml:"enabled"`
	FilePath string `yaml:"filePath"`
}

func (a ArgStruct) Validate() error {
	return nil
}
