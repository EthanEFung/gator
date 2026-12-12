package main

import "fmt"

func handlerHelp(s *state, cmd command) error {
	if len(cmd.args) != 0 {
		return fmt.Errorf("Usage: gator help")
	}

	fmt.Println("Usage: gator <command> [<args>]")
	fmt.Println()
	fmt.Println("Commands:")
	fmt.Println("  help                         Show this help message")
	fmt.Println("  register <username>          Create a user and make it current")
	fmt.Println("  login <username>             Switch the current user")
	fmt.Println("  users                        List users")
	fmt.Println("  addfeed <name> <url>         Add and follow an RSS feed")
	fmt.Println("  feeds                        List all feeds")
	fmt.Println("  follow <feed_url>            Follow an existing feed")
	fmt.Println("  following                    List the current user's feeds")
	fmt.Println("  unfollow <feed_url>          Stop following a feed")
	fmt.Println("  agg <duration>               Fetch feeds repeatedly")
	fmt.Println("  browse [item_limit]          Show recent posts")
	fmt.Println("  reset                        Delete all users and related data")
	return nil
}

type command struct {
	name string
	args []string
}

type commands struct {
	handlers map[string]func(*state, command) error
}

func (c *commands) run(s *state, cmd command) error {
	if s == nil {
		return fmt.Errorf("state is nil")
	}
	if err := c.handlers[cmd.name](s, cmd); err != nil {
		return err
	}
	return nil
}

func (c *commands) register(name string, f func(*state, command) error) {
	c.handlers[name] = f
}
