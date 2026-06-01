package tailwind_test

import (
	"fmt"

	tailwind "github.com/alexisbchz/tailwindgo"
)

func ExampleCompileMinified() {
	out, _ := tailwind.CompileMinified("@tailwind utilities;", []string{"flex", "p-4"})
	fmt.Println(out)
	// Output: :root, :host{--spacing:0.25rem}.flex{display:flex}.p-4{padding:calc(var(--spacing) * 4)}
}

func ExampleCompile() {
	out, _ := tailwind.CompileMinified("@tailwind utilities;", []string{"hover:bg-red-500"})
	fmt.Println(out)
	// Output: :root, :host{--color-red-500:oklch(63.7% 0.237 25.331)}.hover\:bg-red-500{&:hover{@media (hover: hover){background-color:var(--color-red-500)}}}
}
