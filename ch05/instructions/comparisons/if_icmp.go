package comparisons

import (
	"jvmgo/ch05/instructions/base"
	"jvmgo/ch05/rtda"
)

type IF_ICMPEQ struct { base.BranchInstruction }
type IF_ICMPNE struct { base.BranchInstruction }
type IF_ICMPLT struct { base.BranchInstruction }
type IF_ICMPLE struct { base.BranchInstruction }
type IF_ICMPGT struct { base.BranchInstruction }
type IF_ICMPGE struct { base.BranchInstruction }

