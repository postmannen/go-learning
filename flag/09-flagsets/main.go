package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

func combineFlagSets(flagsets []*flag.FlagSet) *flag.FlagSet {
	combinedFS := flag.NewFlagSet("new", flag.ExitOnError)

	for _, fs := range flagsets {
		fs.VisitAll(func(f *flag.Flag) {
			combinedFS.Var(f.Value, f.Name, f.Usage)
		})
	}

	return combinedFS
}

// CheckEnv will create the uppercase env variables from the flag name,
// and check if the flag variable is set. If set
func checkEnv(flagset *flag.FlagSet) {

	flagset.VisitAll(func(f *flag.Flag) {
		env := strings.ToUpper(strings.ReplaceAll(f.Name, "-", "_"))
		v, ok := os.LookupEnv(env)
		if !ok {
			return
		}
		// Bool flags.
		if v == "" && (f.DefValue == "true" || f.DefValue == "false") {
			v = "true"
		}

		// TODO: Make it so..if env var is set, that should be the default.
		f.DefValue = fmt.Sprintf("%v", v)
		err := f.Value.Set(v)
		if err != nil {
			fmt.Fprintf(os.Stderr, "invalid %s=%q: %v\n", env, v, err)
			os.Exit(2)
		}
	})

}

func main() {
	fs1 := flag.NewFlagSet("app", flag.ExitOnError)
	addr := fs1.String("addr", ":8080", "listen address")
	workers := fs1.Int("workers", 1, "worker count")
	verbose := fs1.Bool("verbose", false, "verbose logging")

	fs2 := flag.NewFlagSet("notapp", flag.ExitOnError)
	decimal := fs2.Float64("decimal", 3.14, "decimal number")

	fs := combineFlagSets([]*flag.FlagSet{fs1, fs2})
	fs.Parse(os.Args[1:])

	checkEnv(fs) // env applied last -> env wins

	fmt.Printf("addr=%s workers=%d verbose=%t decimal=%v\n", *addr, *workers, *verbose, *decimal)
}
