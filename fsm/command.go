package fsm

type Command struct {
	Name string
	Args []string
}

func NewCommand(name string, args ...string) *Command {
	return &Command{
		Name: name,
		Args: args,
	}
}

func (c *Command) GetArgs(idx int) (string, bool) {
	if idx < 0 || idx >= len(c.Args) {
		return "", false
	}

	return c.Args[idx], true
}

func (c *Command) ArgsCount() int {
	return len(c.Args)
}

func (c *Command) IsValid() bool {
	return c.Name != "" && c.Args != nil
}
