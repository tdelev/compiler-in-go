package vm

import (
	"fmt"
	"monkey/code"
	"monkey/compiler"
	"monkey/object"
)

const StackSize = 2048

type VM struct {
	constants    []object.Object
	instructions code.Instructions

	stack []object.Object
	sp    int
}

func New(bytecode *compiler.Bytecode) *VM {
	return &VM{
		instructions: bytecode.Instructions,
		constants:    bytecode.Constants,

		stack: make([]object.Object, StackSize),
		sp:    0,
	}
}

func (vm *VM) Run() error {
	for ip := 0; ip < len(vm.instructions); ip++ {
		op := code.Opcode(vm.instructions[ip])

		switch op {

		case code.OpConstant:
			constIndex := code.ReadUint16(vm.instructions[ip+1:])
			ip += 2

			err := vm.push(vm.constants[constIndex])
			if err != nil {
				return err
			}

		case code.OpAdd, code.OpSub, code.OpMul, code.OpDiv:
			vm.executeBinaryOperation(op)
		case code.OpEqual, code.OpNotEqual, code.OpGreaterThan:
			vm.executeBinaryCompareOperation(op)

		case code.OpMinus:
			value := vm.pop()
			if value.Type() != object.INTEGER_OBJ {
				return fmt.Errorf("invalid operand type: %s", value.Type())
			}
			v := value.(*object.Integer).Value
			vm.push(&object.Integer{Value: -v})

		case code.OpBang:
			value := vm.pop()
			if value.Type() == object.BOOLEAN_OBJ {
				v := value.(*object.Boolean).Value
				if v {
					vm.push(object.FALSE)
				} else {
					vm.push(object.TRUE)
				}
			} else if value.Type() == object.INTEGER_OBJ {
				v := value.(*object.Integer).Value
				if v != 0 {
					vm.push(object.FALSE)
				} else {
					vm.push(object.TRUE)
				}
			} else {
				return fmt.Errorf("invalid operand type: %s", value.Type())
			}

		case code.OpTrue:
			vm.push(object.TRUE)

		case code.OpFalse:
			vm.push(object.FALSE)

		case code.OpPop:
			vm.pop()
		}

	}
	return nil
}

func (vm *VM) push(o object.Object) error {
	if vm.sp >= StackSize {
		return fmt.Errorf("stack overflow")
	}

	vm.stack[vm.sp] = o
	vm.sp++
	return nil
}

func (vm *VM) pop() object.Object {
	o := vm.stack[vm.sp-1]
	vm.sp--
	return o
}

func (vm *VM) StackTop() object.Object {
	if vm.sp == 0 {
		return nil
	}

	return vm.stack[vm.sp-1]
}

func (vm *VM) LastPoppedStackElem() object.Object {
	return vm.stack[vm.sp]
}

func (vm *VM) executeBinaryOperation(op code.Opcode) error {
	right := vm.pop()
	left := vm.pop()

	if left.Type() != object.INTEGER_OBJ || right.Type() != object.INTEGER_OBJ {
		return fmt.Errorf("unsupported types for binary operation: %s %s", left.Type(), right.Type())
	}

	return vm.executeBinaryIntegerOperation(op, left, right)
}

func (vm *VM) executeBinaryCompareOperation(op code.Opcode) error {
	right := vm.pop()
	left := vm.pop()

	if left.Type() == object.INTEGER_OBJ && right.Type() == object.INTEGER_OBJ {
		lv := left.(*object.Integer).Value
		rv := right.(*object.Integer).Value
		var result bool
		switch op {
		case code.OpEqual:
			result = lv == rv
		case code.OpNotEqual:
			result = lv != rv
		case code.OpGreaterThan:
			result = lv > rv
		}
		if result {
			vm.push(object.TRUE)
		} else {
			vm.push(object.FALSE)
		}
	}

	if left.Type() == object.BOOLEAN_OBJ && right.Type() == object.BOOLEAN_OBJ {
		lv := left.(*object.Boolean).Value
		rv := right.(*object.Boolean).Value
		var result bool
		switch op {
		case code.OpEqual:
			result = lv == rv
		case code.OpNotEqual:
			result = lv != rv
		default:
			return fmt.Errorf("unsupported operator :%d for types: %s %s", op, left.Type(), right.Type())
		}
		if result {
			vm.push(object.TRUE)
		} else {
			vm.push(object.FALSE)
		}
	}

	return fmt.Errorf("unsupported types for binary compare operation: %s %s", left.Type(), right.Type())
}

func (vm *VM) executeBinaryIntegerOperation(op code.Opcode, left object.Object, right object.Object) error {
	leftValue := left.(*object.Integer).Value
	rightValue := right.(*object.Integer).Value

	var result int64
	switch op {
	case code.OpAdd:
		result = leftValue + rightValue
	case code.OpSub:
		result = leftValue - rightValue
	case code.OpMul:
		result = leftValue * rightValue
	case code.OpDiv:
		result = leftValue / rightValue
	default:
		return fmt.Errorf("unknown integer operator: %d", op)
	}
	return vm.push(&object.Integer{Value: result})
}
