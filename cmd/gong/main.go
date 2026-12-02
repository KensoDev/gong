// Command gong is the CLI for linking git branches and commits to JIRA issues.
package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"

	"github.com/KensoDev/gong"
	"github.com/fatih/color"
	"github.com/urfave/cli"
)

func main() {
	app := cli.NewApp()
	app.Version = "2.6.0"

	var branchType string

	app.Commands = []cli.Command{
		{
			Name:  "login",
			Usage: "Login to your project management tool instance",
			Action: func(c *cli.Context) error {
				clientName := c.Args()[0]
				client, err := gong.NewClient(clientName)

				if err != nil {
					color.Red(err.Error())
					return nil
				}

				_, err = gong.Login(client)

				if err != nil {
					color.Red(err.Error())
					return err
				}

				color.Green("Logged in!")

				return nil
			},
		},
		{
			Name:  "start",
			Usage: "Start working on a ticket. Creates a branch on your local repository",
			Flags: []cli.Flag{
				cli.StringFlag{
					Name:        "type",
					Value:       "feature",
					Usage:       "Type of branch to create eg: feature/{ticket-id}-ticket-title",
					Destination: &branchType,
					EnvVar:      "GONG_DEFAULT_BRANCH_TYPE",
				},
			},
			Action: func(c *cli.Context) error {
				if c.NArg() == 0 {
					color.Red("You have to pass in a ticket id as an argument")
					return nil
				}

				issueID := c.Args()[0]

				client, err := gong.NewAuthenticatedClient()

				if err != nil {
					color.Red("Problem authenticating: %s", err.Error())
					return nil
				}

				branchName, err := gong.Start(client, branchType, issueID)
				if err != nil {
					color.Red("Problem with starting the issue: %s", err.Error())
					return nil
				}

				cmd := "git"
				args := []string{"checkout", "-b", branchName}

				out, err := exec.Command(cmd, args...).CombinedOutput()

				if err != nil {
					fmt.Fprint(os.Stderr, string(out))
					return nil
				}

				color.Green(string(out))

				// Check and offer to install git hooks
				offerHooks()

				return nil
			},
		},
		{
			Name:  "browse",
			Usage: "Browse to the jira URL of the branch you are working on",
			Action: func(c *cli.Context) error {
				cmd := "git"
				args := []string{"rev-parse", "--abbrev-ref", "HEAD"}

				out, err := exec.Command(cmd, args...).Output()

				if err != nil {
					return err
				}

				branchName := string(out)

				client, err := gong.NewAuthenticatedClient()

				if err != nil {
					color.Red(err.Error())
					return err
				}

				url, err := gong.Browse(client, branchName)

				if err != nil {
					color.Red(err.Error())
					return err
				}

				if err := exec.Command("open", url).Run(); err != nil {
					color.Red("Could not open %s: %s", url, err.Error())
					return err
				}

				return nil
			},
		},
		{
			Name:  "comment",
			Usage: "Comment on the ticket for the branch you are working on",
			Action: func(c *cli.Context) error {
				bytes, err := io.ReadAll(os.Stdin)

				if err != nil {
					color.Red("Could not read stdin")
					return err
				}

				comment := string(bytes)

				cmd := "git"
				args := []string{"rev-parse", "--abbrev-ref", "HEAD"}

				out, err := exec.Command(cmd, args...).Output()

				if err != nil {
					message := fmt.Sprintf("Could not post message: %s. This can happen on empty repos", err)
					color.Red(message)
					return err
				}

				branchName := string(out)

				client, err := gong.NewAuthenticatedClient()

				if err != nil {
					color.Red(err.Error())
					return err
				}

				err = gong.Comment(client, branchName, comment)

				if err != nil {
					color.Red(err.Error())
					return err
				}

				return nil

			},
		},
		{
			Name:  "prepare-commit-message",
			Usage: "This is a prepare-commit-message hook for git",
			Action: func(c *cli.Context) error {
				client, err := gong.NewAuthenticatedClient()

				if err != nil {
					color.Red("Problem with starting the issue")
					return err
				}

				cmd := "git"
				args := []string{"rev-parse", "--abbrev-ref", "HEAD"}

				out, err := exec.Command(cmd, args...).Output()

				if err != nil {
					return err
				}

				branchName := string(out)
				bytes, err := io.ReadAll(os.Stdin)

				if err != nil {
					color.Red("Could not read stdin")
					return err
				}

				commitMessage := string(bytes)
				newCommitMessge := gong.PrepareCommitMessage(client, branchName, commitMessage)

				fmt.Println(newCommitMessge)

				return nil
			},
		},
		{
			Name:  "create",
			Usage: "Create a new issue interactively. Usage: gong create <PROJECT-KEY>",
			Action: func(c *cli.Context) error {
				if c.NArg() == 0 {
					color.Red("You must provide a project key (e.g., gong create OPS)")
					return nil
				}

				projectKey := c.Args()[0]

				client, err := gong.NewAuthenticatedClient()

				if err != nil {
					color.Red("Problem starting a client: %s", err.Error())
					return err
				}

				branchName, err := gong.Create(client, projectKey)

				if err != nil {
					color.Red("Problem creating issue: %s", err.Error())
					return err
				}

				color.Green("Success! Now working on branch: %s", branchName)

				// Check and offer to install git hooks
				offerHooks()

				return nil
			},
		},
		{
			Name:  "install-hooks",
			Usage: "Install git hooks to auto-add ticket IDs to commits",
			Action: func(c *cli.Context) error {
				err := gong.InstallHooks()
				if err != nil {
					color.Red("Failed to install hooks: %s", err.Error())
					return err
				}
				return nil
			},
		},
	}

	if err := app.Run(os.Args); err != nil {
		os.Exit(1)
	}
}

// offerHooks prompts to install the git hook. The branch already exists at
// this point, so a hook failure is a warning, not a command failure.
func offerHooks() {
	if err := gong.CheckAndInstallHooks(); err != nil {
		color.Yellow("Could not install git hooks: %s", err.Error())
	}
}
