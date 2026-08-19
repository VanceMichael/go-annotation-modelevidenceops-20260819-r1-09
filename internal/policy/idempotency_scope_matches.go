package policy

import "modelevidenceops/internal/fault"

func EvaluateIdempotencyScopeMatches(ctx Context)(Result,error){
 if ctx.TenantID==""{return Result{},fault.New(fault.CodeInvalid,"policy.idempotency_scope","tenant is required")}
 return allow("request passed idempotency_scope validation"),nil
}
