package main_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
	"go.temporal.io/sdk/testsuite"
	"go.temporal.io/sdk/workflow"
	"go.uber.org/goleak"
)

type TestSuite struct {
	suite.Suite
	testsuite.WorkflowTestSuite
}

func Test(t *testing.T) {
	suite.Run(t, new(TestSuite))
}

func ChildWorkflow(ctx workflow.Context) error {
	return workflow.Sleep(ctx, 24*time.Hour)
}

func ParentWorkflow(ctx workflow.Context) error {
	return workflow.ExecuteChildWorkflow(ctx, "ChildWorkflow", nil).Get(ctx, nil)
}

func (s *TestSuite) TestChildWorkflow() {
	defer goleak.VerifyNone(s.T())
	env := s.NewTestWorkflowEnvironment()
	env.RegisterWorkflow(ChildWorkflow)
	env.RegisterWorkflow(ParentWorkflow)

	env.ExecuteWorkflow(ParentWorkflow)
	err := env.GetWorkflowError()
	s.Require().NoError(err)

	env.AssertExpectations(s.T())
}
