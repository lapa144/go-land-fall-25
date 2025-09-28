//go:build !solution

package main

import (
	"fmt"
	"strconv"
	"strings"
)

type OpKind int

const (
	opPush OpKind = iota
	opAdd
	opSub
	opMul
	opDiv
	opDup
	opOver
	opDrop
	opSwap
)

type Instruction struct {
	kind OpKind
	val  int
}

type Word struct {
	code []Instruction
}

type Evaluator struct {
	stack []int
	dict  map[string]Word
}

func NewEvaluator() *Evaluator {
	e := &Evaluator{
		stack: make([]int, 0, 16),
		dict:  make(map[string]Word),
	}

	e.installBuiltins()

	return e
}

func (e *Evaluator) Process(row string) ([]int, error) {
	tokens := strings.Fields(row)

	for i := 0; i < len(tokens); i++ {
		tok := tokens[i]

		if tok == ":" {
			i++

			if i >= len(tokens) {
				return nil, fmt.Errorf("definition error: missing word name after ':'")
			}

			nameRaw := tokens[i]
			name := strings.ToLower(nameRaw)

			if _, err := strconv.Atoi(name); err == nil {
				return nil, fmt.Errorf(
					"definition error: word name cannot be a number: %s",
					nameRaw,
				)
			}

			bodyStart := i + 1

			j := bodyStart
			for j < len(tokens) && tokens[j] != ";" {
				j++
			}

			if j >= len(tokens) {
				return nil, fmt.Errorf(
					"definition error: missing ';' for word %s",
					nameRaw,
				)
			}

			body := tokens[bodyStart:j]

			code, err := e.compile(body)
			if err != nil {
				return nil, err
			}

			e.dict[name] = Word{code: code}

			i = j

			continue
		}

		if n, err := strconv.Atoi(tok); err == nil {
			e.stack = append(e.stack, n)

			continue
		}

		name := strings.ToLower(tok)
		w, ok := e.dict[name]

		if !ok {
			return nil, fmt.Errorf("unknown word: %s", tok)
		}

		if err := e.exec(w.code); err != nil {
			return nil, err
		}
	}

	out := make([]int, len(e.stack))
	copy(out, e.stack)

	return out, nil
}

func (e *Evaluator) exec(code []Instruction) error {
	for _, ins := range code {
		switch ins.kind {
		case opPush:
			e.stack = append(e.stack, ins.val)

		case opAdd:
			a, b, err := e.pop2()
			if err != nil {
				return err
			}

			e.stack = append(e.stack, a+b)

		case opSub:
			a, b, err := e.pop2()
			if err != nil {
				return err
			}

			e.stack = append(e.stack, a-b)

		case opMul:
			a, b, err := e.pop2()
			if err != nil {
				return err
			}

			e.stack = append(e.stack, a*b)

		case opDiv:
			a, b, err := e.pop2()
			if err != nil {
				return err
			}

			if b == 0 {
				return fmt.Errorf("division by zero")
			}

			e.stack = append(e.stack, a/b)

		case opDup:
			if len(e.stack) < 1 {
				return fmt.Errorf("stack underflow")
			}

			top := e.stack[len(e.stack)-1]
			e.stack = append(e.stack, top)

		case opOver:
			if len(e.stack) < 2 {
				return fmt.Errorf("stack underflow")
			}

			sec := e.stack[len(e.stack)-2]
			e.stack = append(e.stack, sec)

		case opDrop:
			if len(e.stack) < 1 {
				return fmt.Errorf("stack underflow")
			}

			e.stack = e.stack[:len(e.stack)-1]

		case opSwap:
			a, b, err := e.pop2()
			if err != nil {
				return err
			}

			e.stack = append(e.stack, b, a)
		}
	}

	return nil
}

func (e *Evaluator) compile(tokens []string) ([]Instruction, error) {
	out := make([]Instruction, 0, len(tokens))

	for _, t := range tokens {
		if n, err := strconv.Atoi(t); err == nil {
			out = append(out, Instruction{kind: opPush, val: n})

			continue
		}

		name := strings.ToLower(t)
		w, ok := e.dict[name]

		if !ok {
			return nil, fmt.Errorf("unknown word in definition: %s", t)
		}

		part := make([]Instruction, len(w.code))
		copy(part, w.code)

		out = append(out, part...)
	}

	return out, nil
}

func (e *Evaluator) pop2() (int, int, error) {
	if len(e.stack) < 2 {
		return 0, 0, fmt.Errorf("stack underflow")
	}

	b := e.stack[len(e.stack)-1]
	a := e.stack[len(e.stack)-2]

	e.stack = e.stack[:len(e.stack)-2]

	return a, b, nil
}

func (e *Evaluator) installBuiltins() {
	e.addBuiltin("+", opAdd)
	e.addBuiltin("-", opSub)
	e.addBuiltin("*", opMul)
	e.addBuiltin("/", opDiv)
	e.addBuiltin("dup", opDup)
	e.addBuiltin("over", opOver)
	e.addBuiltin("drop", opDrop)
	e.addBuiltin("swap", opSwap)
}

func (e *Evaluator) addBuiltin(name string, k OpKind) {
	e.dict[strings.ToLower(name)] = Word{
		code: []Instruction{
			{kind: k},
		},
	}
}
