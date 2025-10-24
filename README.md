```shell
go test ./...
2025/10/24 08:57:16 INFO  ExecuteChildWorkflow WorkflowType ChildWorkflow
2025/10/24 08:57:16 DEBUG Auto fire timer TimerID 3 TimerDuration 24h0m0s TimeSkipped 24h0m0s
--- FAIL: Test (0.45s)
    --- FAIL: Test/TestChildWorkflow (0.45s)
        do_test.go:39: found unexpected goroutines:
            [Goroutine 38 in state chan receive, with go.temporal.io/sdk/internal.(*testWorkflowEnvironmentImpl).startMainLoop on top of the stack:
            go.temporal.io/sdk/internal.(*testWorkflowEnvironmentImpl).startMainLoop(0x1400011d188?)
            	/Users/martinwohlfart/go/pkg/mod/go.temporal.io/sdk@v1.37.0/internal/internal_workflow_testsuite.go:811 +0x64
            go.temporal.io/sdk/internal.(*testWorkflowEnvironmentImpl).executeWorkflowInternal(0x1400011d188, 0x0, {0x10082328e, 0xd}, 0x14000306c80)
            	/Users/martinwohlfart/go/pkg/mod/go.temporal.io/sdk@v1.37.0/internal/internal_workflow_testsuite.go:607 +0x384
            created by go.temporal.io/sdk/internal.(*testWorkflowEnvironmentImpl).executeChildWorkflowWithDelay in goroutine 37
            	/Users/martinwohlfart/go/pkg/mod/go.temporal.io/sdk@v1.37.0/internal/internal_workflow_testsuite.go:2409 +0x1b8
            ]
FAIL
FAIL	temporal-childwf-reproduction	0.778s
FAIL
```