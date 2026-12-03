package ast

import (
	"go/ast"
	"io"
)

type Ast interface {
	Parse(filename string, writer io.Writer) (file *ast.File, err error) // Parse the file and return the AST
	Rollback(file *ast.File) error                                       // Rollback the AST to remove the injected code
	Injection(file *ast.File) error                                      // Inject the code into the AST
	Format(filename string, writer io.Writer, file *ast.File) error      // Format the AST and write it to the writer
}
