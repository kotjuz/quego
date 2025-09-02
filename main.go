package main

import (
	"fmt"

	"github.com/kotjuz/quego/job"
)

func main() {
	fmt.Println(job.NewJob("test", map[string]interface{}{"test": 1}))
}
