module github.com/alumigo/function

go 1.27

replace (
	github.com/alumigo/errors => ../errors
	github.com/alumigo/i18n => ../i18n
	github.com/alumigo/number => ../number
)

require github.com/stretchr/testify v1.12.1

require go.yaml.in/yaml/v3 v3.0.5 // indirect
