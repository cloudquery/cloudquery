package spec

import "github.com/Azure/azure-sdk-for-go/sdk/azcore/cloud"

type Cloud string

const (
	CloudPublic       Cloud = "public"
	CloudUSGovernment Cloud = "usgovernment"
	CloudChina        Cloud = "china"
)

var blobHostSuffixes = map[Cloud]string{
	CloudPublic:       "blob.core.windows.net",
	CloudUSGovernment: "blob.core.usgovcloudapi.net",
	CloudChina:        "blob.core.chinacloudapi.cn",
}

func (c Cloud) orDefault() Cloud {
	if c == "" {
		return CloudPublic
	}
	return c
}

func (c Cloud) Configuration() cloud.Configuration {
	switch c.orDefault() {
	case CloudUSGovernment:
		return cloud.AzureGovernment
	case CloudChina:
		return cloud.AzureChina
	default:
		return cloud.Configuration{}
	}
}
