package testdemo

import "fmt"

func GetAlphabet(key string) ([]string, error)  {
	az := []string {"A","B","C","D","E","F","G","H","I","J","K","L","M","N","O","P","Q","R","S","T","U","V","W","X","Y","Z"}

	m := map[string][]string {
		"US": az,
		"UK": az,
	}

	if val, ok := m[key]; ok {
		return val, nil
	}
	return nil, fmt.Errorf("key %s not found", key)
}