package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"regexp"
	"strings"
)

var emoOk = '\U00002705'
var emoNok = '\U0000274C'

type SString struct {
	text string
}

func (ss SString) stripMargin() string {
	m1 := regexp.MustCompile(`^\s+\|`)

	splitted := strings.Split(ss.text, "\n")
	for idx, txt := range splitted {
		splitted[idx] = m1.ReplaceAllString(txt, "")
	}
	return strings.Join(splitted, "\n")
}

func getStructByName(A []IProxyManageranager, B string) IProxyManageranager {
	for _, a := range A {

		if strings.Contains(strings.ToLower(fmt.Sprintf("%T", a)), strings.ToLower(B)) {
			return a
		}
	}
	return nil
}

type TurnOnOff struct {
	flag *flag.FlagSet
	// help *bool
	all *bool
	// name *string
}

func On(to TurnOnOff, checkers []IProxyManageranager) {
	helperMsg := SString{`Usage: pm turn-on < name | [OPTIONS] >

			|Args:
			|  name: Name of application, example: apt

			|Options:
			|  -all: Turn on all applications

			|Example:

			|  # Turn on proxy for apt
			|  pm turn-on apt

			|  # Turn on proxy for all
			|  pm turn-on -all
		`}.stripMargin()

	to.flag.Usage = func() {
		fmt.Print(helperMsg)
	}
	to.flag.Parse(os.Args[2:])

	// if *to.help {
	// 	fmt.Print(helperMsg)
	// 	os.Exit(0)
	// }

	if *to.all {
		fmt.Println("  all:", *to.all)

		err := []error{}
		for _, check := range checkers {
			if !check.IsOn() {
				err = append(err, check.TurnOn())
			}
		}
		for _, errs := range err {
			if errs != nil {
				log.Fatal(errs)
			}
		}
		os.Exit(0)
	}

	appName := ""
	if to.flag.NArg() > 0 {
		appName = to.flag.Arg(0)
	}

	if len(appName) > 0 {

		oneChecker := getStructByName(checkers, appName)

		if oneChecker == nil {
			fmt.Printf("WARN: Application not found in this name: %s\n", appName)
			fmt.Println("Check names with 'status' command")
			os.Exit(0)
		}

		if !oneChecker.IsOn() {
			err := oneChecker.TurnOn()
			if err != nil {
				log.Fatalf("FATAL: Cant turn on proxy with this application: %s, err: %s", appName, err)
			}
			fmt.Printf("%s turned on successfully", appName)
		} else {

			fmt.Printf("%s was already turned on.", appName)
		}

		os.Exit(0)
	}

	fmt.Println()
	log.Fatal(" !!! No or wrong flag given !!! \n\n", helperMsg)
}

func Off(to TurnOnOff, checkers []IProxyManageranager) {
	// to.flag.Parse(os.Args[2:])
	helperMsg := SString{`Usage: pm turn-off < name | [OPTIONS] >

			|Args:
			|  name: Name of application, example: apt

			|Options:
			|  -all: Turn off all applications

			|Example:

			|  # Turn off proxy for apt
			|  pm turn-off apt

			|  # Turn off proxy for all
			|  pm turn-off -all
		`}.stripMargin()

	to.flag.Usage = func() {
		fmt.Print(helperMsg)
	}
	to.flag.Parse(os.Args[2:])

	// if *to.help {
	// 	fmt.Print(helperMsg)
	// }

	if *to.all {
		err := []error{}
		for _, check := range checkers {
			if check.IsOn() {
				err = append(err, check.TurnOff())
			}
		}
		for _, errs := range err {
			if errs != nil {
				log.Fatal(errs)
			}
		}
		os.Exit(0)
	}

	appName := ""
	if to.flag.NArg() > 0 {
		appName = to.flag.Arg(0)
	}

	if len(appName) > 0 {

		oneChecker := getStructByName(checkers, appName)

		if oneChecker == nil {
			fmt.Printf("WARN: Application not found in this name: %s\n", appName)
			fmt.Println("Check names with 'status' command")
			os.Exit(0)
		}

		if oneChecker.IsOn() {
			err := oneChecker.TurnOff()
			if err != nil {
				log.Fatalf("FATAL: Cant turn off proxy with this application: %s, err: %s", appName, err)
			}
			fmt.Printf("%s turned off successfully", appName)
		} else {

			fmt.Printf("%s was already turned off.", appName)
		}

		os.Exit(0)
	}

	fmt.Println()
	log.Fatal(" !!! No or wrong flag given !!! \n\n", helperMsg)
}

func Command(checkers []IProxyManageranager) {

	status := flag.NewFlagSet("status", flag.ExitOnError)
	turnOn := flag.NewFlagSet("turn-on", flag.ExitOnError)
	turnOff := flag.NewFlagSet("turn-off", flag.ExitOnError)

	_On := TurnOnOff{
		turnOn,
		turnOn.Bool("all", false, "Turn on all"),
	}

	_Off := TurnOnOff{
		turnOff,
		turnOff.Bool("all", false, "Turn off all"),
	}

	if len(os.Args) < 2 {
		fmt.Println("expected 'foo' or 'bar' subcommands")
		os.Exit(1)
	}

	switch os.Args[1] {

	case "turn-on":
		On(_On, checkers)
	case "turn-off":
		Off(_Off, checkers)
	case "status":
		status.Parse(os.Args[2:])

		colDistance := 10

		for _, check := range checkers {
			name := strings.ReplaceAll(fmt.Sprintf("%T", check), "main.", "")
			spaces := strings.Repeat(" ", colDistance-len(name))
			if check.IsOn() {
				name += spaces + string(emoOk)
			} else {
				name += spaces + string(emoNok)
			}
			fmt.Println(name)
		}
	default:

		helperMsg := SString{`Usage: %s [OPTIONS] COMMAND

		 |ProxyManager aka turn off and on proxys in debian like systems

		 |Common Commands:
		 |  status     Get proxy settings is enabled or not
		 |  turn-on    Turn on one or all proxy settings
		 |  turn-off   Turn off one or all proxy settings
		`}.stripMargin()

		fmt.Printf(helperMsg, os.Args[0])
		os.Exit(0)
	}
}
