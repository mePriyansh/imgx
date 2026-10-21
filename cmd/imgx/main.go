package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

// Struct to handle the image and max-size text
type Config struct {
	Image, MaxSize string
}

// usage function taking writer - caller picks stderr or stdout
func usage(writer io.Writer) {
	fmt.Fprintln(writer, "A tool to analyze images without running docker daemon")
	fmt.Fprintln(writer, "Available commands: ")
	fmt.Fprintln(writer, "analyze        Analyze the image directly from the registry")
	fmt.Fprintln(writer, "imgx analyze IMAGE-NAME [--flag]")
	fmt.Fprintln(writer, "Flags of analyze available at: imgx analyze -h")
}

func main() {
	// first length check to check if length os.Args is less than 2 then stderror and print usage and exit 1
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Inadequate number of commands passed, Check:")
		usage(os.Stderr)
		os.Exit(1)
	}
	// switch on os.Args[1] to check the command used analyze, --help or anything else
	switch os.Args[1] {

	// case analyze
	case "analyze":
		// second length check that len of os.Args less than 3 and if error stderr and exit 1, else Args[2] is image
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "Image needed, Please give an image to check")
			os.Exit(1)
		}

		var cfg Config
		// flag set to make it possible to only use the flag that are defined in main func and --max-size as text in struct
		analyzeCmd := flag.NewFlagSet("analyze", flag.ExitOnError)
		// update so that the flag is stored as stdout
		analyzeCmd.SetOutput(os.Stdout)
		// variables for Analyze Cmd
		cfg.Image = os.Args[2]
		analyzeCmd.StringVar(&cfg.MaxSize, "max-size", "", "To define the max size")
		//check if Args[2] is -h or --help
		if (os.Args[2] == "-h") || (os.Args[2] == "--help") {
			// if it is then parse from Args[2:]
			analyzeCmd.Parse(os.Args[2:])
		}
		// check if Args[2] starts with -
		if strings.HasPrefix(os.Args[2], "-") {
			// exit 1 and print please provide a valid image
			fmt.Fprintln(os.Stderr, "Please provide a valid image")
			os.Exit(1)
		}
		// parse Args[3:] to feed the print
		analyzeCmd.Parse(os.Args[3:])
		// print image name and maz-size and exit 0
		fmt.Println("Image Name:", cfg.Image)
		fmt.Println("Max Size:", cfg.MaxSize)
		// case --help
	case "--help":
		// to use usage as stdout and act as help and exit 0
		usage(os.Stdout)
		os.Exit(0)

	// case default
	// to define all other case and print the unkown word and usage and stderr and exit 1
	default:
		fmt.Fprintln(os.Stderr, "Invalid command used:", os.Args[1])
		usage(os.Stderr)
		os.Exit(1)
	}

}
