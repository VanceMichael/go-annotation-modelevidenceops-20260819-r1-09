package policy

func EvaluateIdempotencyScopeMatches(ctx Context) (Result, error) {
	contract := newDecisionContract(ctx, "idempotency_scope")
	contract.RequireTenant()
	contract.RejectWhen(!ctx.Flags["scope_matches"], "idempotency_scope precondition failed")
	return contract.Result()
}
