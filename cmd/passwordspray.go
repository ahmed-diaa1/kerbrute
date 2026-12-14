package cmd

import (
	"bufio"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ropnop/kerbrute/util"

	"github.com/spf13/cobra"
)

var usernameList string
var password string
var sprayPassword string

// var userAsPass bool

var passwordSprayCmd = &cobra.Command{
	Use:   "passwordspray [flags] <username_wordlist> <password>",
	Short: "Test a single password against a list of users",
	Long: `Will perform a password spray attack against a list of users using Kerberos Pre-Authentication by requesting a TGT from the KDC.
If no domain controller is specified, the tool will attempt to look one up via DNS SRV records.
A full domain is required. The domain is used as the Kerberos realm exactly as typed; pass --realm if the realm is different (for example on MIT or Heimdal KDCs, which are case sensitive).
Succesful logins will be displayed on stdout.
WARNING: use with caution - failed Kerberos pre-auth can cause account lockouts

If the password starts with a dash, pass it with -p/--password or after a -- separator:
  kerbrute passwordspray -d corp.com users.txt -p '-Summer2026!'
  kerbrute passwordspray -d corp.com users.txt -- -Summer2026!`,
	Args:   cobra.MinimumNArgs(1),
	PreRun: setupSession,
	Run:    passwordSpray,
}

func init() {
	passwordSprayCmd.Flags().BoolVar(&userAsPass, "user-as-pass", false, "Spray every account with the username as the password")
	passwordSprayCmd.Flags().StringVarP(&sprayPassword, "password", "p", "", "Password to spray with. Use this (or a -- separator) when the password starts with a dash")
	rootCmd.AddCommand(passwordSprayCmd)

}

// resolveSprayPassword picks the password to spray from the --password flag or
// from the positional arguments. A password that starts with a dash reaches the
// positional arguments only when it is passed after a -- separator, so the flag
// exists for the case where the caller does not want to think about that.
func resolveSprayPassword(args []string, flagPassword string) (string, error) {
	if flagPassword != "" {
		return flagPassword, nil
	}
	switch {
	case len(args) == 2:
		return args[1], nil
	case len(args) > 2:
		return "", fmt.Errorf("too many arguments: expected <username_wordlist> <password>, got %d. Quote the password or pass it with -p", len(args))
	default:
		return "", fmt.Errorf("you must specify a password to spray with, or --user-as-pass")
	}
}

func passwordSpray(cmd *cobra.Command, args []string) {
	usernamelist := args[0]
	if !userAsPass {
		resolved, err := resolveSprayPassword(args, sprayPassword)
		if err != nil {
			logger.Log.Error(err.Error())
			os.Exit(1)
		}
		password = resolved
	} else {
		password = "foobar" //it doesn't matter, won't use it
	}
	stopOnSuccess = false

	usersChan := make(chan string, threads)
	defer cancel()

	var wg sync.WaitGroup
	wg.Add(threads)

	var scanner *bufio.Scanner
	if usernamelist != "-" {
		file, err := os.Open(usernamelist)
		if err != nil {
			logger.Log.Error(err.Error())
			return
		}
		defer file.Close()
		scanner = bufio.NewScanner(file)
	} else {
		scanner = bufio.NewScanner(os.Stdin)
	}

	for i := 0; i < threads; i++ {
		go makeSprayWorker(ctx, usersChan, &wg, password, userAsPass)
	}

	start := time.Now()

Scan:
	for scanner.Scan() {
		select {
		case <-ctx.Done():
			break Scan
		default:
			usernameline := scanner.Text()
			username, err := util.FormatUsername(usernameline)
			if err != nil {
				logger.Log.Debugf("[!] %q - %v", usernameline, err.Error())
				continue
			}
			time.Sleep(time.Duration(delay) * time.Millisecond)
			usersChan <- username
		}
	}
	close(usersChan)
	wg.Wait()

	finalCount := atomic.LoadInt32(&counter)
	finalSuccess := atomic.LoadInt32(&successes)
	logger.Log.Infof("Done! Tested %d logins (%d successes) in %.3f seconds", finalCount, finalSuccess, time.Since(start).Seconds())

	if err := scanner.Err(); err != nil {
		logger.Log.Error(err.Error())
	}
}
