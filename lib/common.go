package lib

import (
	"encoding/json"
	"fmt"
	"os"
)

// CheckErr hhh
func CheckErr(e error) {
	if e != nil {
		panic(e)
	}
}

// GetConfig hhh
func GetConfig() (map[string]interface{}, error) {
	dat, err := os.ReadFile("./go_sp_web.conf")
	CheckErr(err)

	var mmcpConfig map[string]interface{}
	if err := json.Unmarshal(dat, &mmcpConfig); err != nil {
		panic(err)
	}

	return mmcpConfig, nil
}

// JIJI hhh
func JIJI(pLog interface{}) {
	fmt.Println("-")
	fmt.Println("-------------------------------------------------------------------------------")
	fmt.Println(pLog)
	fmt.Println("-------------------------------------------------------------------------------")
	fmt.Println("-")
}
