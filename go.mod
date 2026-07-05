module github.com/cloudboss/unobin-library-gcp

go 1.26.2

require (
	github.com/GoogleCloudPlatform/magic-modules/mmv1 v0.0.0
	github.com/cloudboss/unobin v0.0.0
	github.com/stretchr/testify v1.11.1
)

require (
	github.com/davecgh/go-spew v1.1.1 // indirect
	github.com/go-viper/mapstructure/v2 v2.5.0 // indirect
	github.com/golang/glog v1.2.5 // indirect
	github.com/pmezard/go-difflib v1.0.0 // indirect
	golang.org/x/exp v0.0.0-20240222234643-814bf88cf225 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)

replace github.com/GoogleCloudPlatform/magic-modules/mmv1 => ../magic-modules/mmv1

replace github.com/cloudboss/unobin => ../unobin
