package main

import "fmt"

func main() {
	cmd := parseCmd()

	if cmd.versionFlag {
		fmt.Println("version 0.0.1")
	} else if cmd.helpFlag || cmd.class == "" {
		printUsage()
	} else {
		startJVM(cmd)
	}
}

func startJVM(cmd *Cmd) {
	fmt.Printf("classpath: %s\n", cmd.cpOption)
	fmt.Printf("class: %s\n", cmd.class)
	fmt.Printf("args: %v\n", cmd.args)
}