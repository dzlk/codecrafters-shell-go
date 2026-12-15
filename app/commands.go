package main

import (
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
)

const (
	ExitCmd string = "exit"
	TypeCmd string = "type"
	EchoCmd string = "echo"
	PwdCmd  string = "pwd"
	CdCmd   string = "cd"

	UnknownCmd string = "unknown"
)

type Cmd struct {
	Name string
	Args Args

	Path   string
	SubCmd *Cmd
}

func (cmd *Cmd) Is(name string) bool {
	return cmd.Name == name
}

func (cmd *Cmd) IsExit() bool {
	return cmd.Is(ExitCmd)
}

func (cmd *Cmd) IsExternal() bool {
	return cmd.Path != ""
}

func (cmd *Cmd) IsUnknown() bool {
	return cmd.Name == UnknownCmd
}

type CmdParser struct {
	binDirs []string
}

func NewCmdParser(pathList string) *CmdParser {
	binDirs := []string{}
	dirs := filepath.SplitList(pathList)

	for _, d := range dirs {
		info, err := os.Stat(d)
		if !os.IsNotExist(err) && info.IsDir() {
			binDirs = append(binDirs, d)
		}
	}

	return &CmdParser{binDirs: binDirs}
}

func (p *CmdParser) Parse(s string) Cmd {
	s = strings.Trim(s, " ")
	name, unparsedArgs, _ := strings.Cut(s, " ")
	args := newArgs(unparsedArgs)

	switch name {
	case ExitCmd:
		return Cmd{Name: ExitCmd}
	case EchoCmd:
		return Cmd{Name: EchoCmd, Args: args}
	case TypeCmd:
		cmd := p.Parse(args.Raw())
		return Cmd{Name: TypeCmd, Args: args, SubCmd: &cmd}
	case PwdCmd:
		return Cmd{Name: PwdCmd}
	case CdCmd:
		return Cmd{Name: CdCmd, Args: args}
	}

	// check if cmd is external program
	cmdPath := ""
	for _, d := range p.binDirs {
		path, err := exec.LookPath(path.Join(d, name))
		if err == nil {
			cmdPath = path
			break
		}
	}

	if cmdPath != "" {
		return Cmd{Name: name, Args: args, Path: cmdPath}
	}

	return Cmd{Name: UnknownCmd, Args: newArgs(name)}
}

type Args struct {
	unparsed string
	items    []string
}

func newArgs(input string) Args {
	args := Args{unparsed: input, items: []string{}}

	opened := false
	collected := strings.Builder{}
	flush := func(b strings.Builder, d bool) {
		if b.Len() == 0 {
			return
		}

		if d {
			args.items = append(args.items, b.String())
			return
		}

		str := b.String()
		fi := -1
		for i, c := range str {
			if c == ' ' {
				if fi != -1 {
					args.items = append(args.items, str[fi:i])
					fi = -1
				}

				if i == 0 || str[i-1] != ' ' {
					args.items = append(args.items, " ")
				}

				continue
			}

			if fi == -1 {
				fi = i
			}
		}

		if fi != -1 {
			args.items = append(args.items, str[fi:])
		}
	}

	for _, c := range args.unparsed {
		if c == '\'' {
			flush(collected, opened)
			opened = !opened
			collected.Reset()
			continue
		}

		collected.WriteRune(c)
	}

	flush(collected, opened)

	return args
}

func (a Args) Raw() string {
	return a.unparsed
}

func (a Args) Len() int {
	return len(a.items)
}

func (a Args) List() []string {
	return a.items
}
