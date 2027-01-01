// Command theme builds and inspects offline CampusOS style packages.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/campusos/CampusOS/sdk/theme"
)

const usage = `CampusOS v3 风格包工具
  campusos-theme init -target web -id my-style -out project
  campusos-theme validate -in project
  campusos-theme build -in project -out my-style.json
  campusos-theme unpack -in my-style.json -out editable
  campusos-theme preview -in my-style.json -out preview.html

目标为 web、admin 或 personal-space。校验和预览也可直接读取项目目录。
所有输出必须使用新路径。请在现有父目录下创建，构建产物保存在项目目录之外。`

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "campusos-theme:", err)
		os.Exit(1)
	}
}
func run(args []string, w io.Writer) error {
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" || args[0] == "-h" {
		fmt.Fprintln(w, usage)
		return nil
	}
	command := args[0]
	fs := flag.NewFlagSet(command, flag.ContinueOnError)
	fs.SetOutput(w)
	var input, output, target, id string
	switch command {
	case "init":
		fs.StringVar(&target, "target", theme.Web, "web / admin / personal-space")
		fs.StringVar(&id, "id", "my-style", "风格包标识")
	case "build", "validate", "unpack", "preview":
		fs.StringVar(&input, "in", "", "输入文件或目录")
	default:
		return fmt.Errorf("未知命令 %q", command)
	}
	if command != "validate" {
		fs.StringVar(&output, "out", "", "新输出路径")
	}
	if err := fs.Parse(args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if fs.NArg() != 0 || (command != "init" && input == "") || (command != "validate" && output == "") {
		return errors.New("请核对输入与输出路径，运行 help 查看用法")
	}
	var p theme.Pack
	var err error
	if input != "" && output != "" {
		if err := separateOutput(input, output); err != nil {
			return err
		}
	}
	if command == "init" {
		p = theme.New(target, id)
	} else {
		p, err = load(command, input)
		if err != nil {
			return err
		}
	}
	data, err := theme.Encode(p)
	if err != nil {
		return err
	}
	switch command {
	case "build":
		err = saveDocument(output, data)
	case "init", "unpack":
		err = saveProject(output, p)
	case "preview":
		var html []byte
		html, err = render(p, data)
		if err == nil {
			err = saveDocument(output, html)
		}
	}
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "OK  %s/%s  %s  %d bytes\n", p.Target, p.ID, p.Version, len(data))
	return nil
}
