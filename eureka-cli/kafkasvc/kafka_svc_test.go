package kafkasvc

import (
	"bytes"
	"fmt"
	"os/exec"
	"testing"

	"github.com/folio-org/eureka-setup/eureka-cli/errors"
	"github.com/folio-org/eureka-setup/eureka-cli/internal/testhelpers"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestNew(t *testing.T) {
	// Arrange
	action := testhelpers.NewMockAction()
	mockExec := new(testhelpers.MockCommandExecutor)

	// Act
	svc := New(action, mockExec)

	// Assert
	assert.NotNil(t, svc)
	assert.Equal(t, action, svc.Action)
	assert.Equal(t, mockExec, svc.ExecSvc)
}

func TestCheckBrokerReadiness_Success(t *testing.T) {
	// Arrange
	action := testhelpers.NewMockAction()
	mockExec := new(testhelpers.MockCommandExecutor)
	svc := New(action, mockExec)

	stdout := bytes.NewBufferString("broker version info")
	stderr := bytes.NewBuffer(nil)

	mockExec.On("ExecReturnOutput", mock.MatchedBy(func(cmd *exec.Cmd) bool {
		return len(cmd.Args) >= 4 &&
			cmd.Args[0] == "docker" &&
			cmd.Args[1] == "exec" &&
			cmd.Args[2] == "-i" &&
			cmd.Args[3] == "kafka-tools"
	})).Return(*stdout, *stderr, nil).Once()

	// Act
	err := svc.CheckBrokerReadiness()

	// Assert
	assert.NoError(t, err)
	mockExec.AssertExpectations(t)
}

func TestCheckBrokerReadiness_CommandError(t *testing.T) {
	// Arrange
	action := testhelpers.NewMockAction()
	mockExec := new(testhelpers.MockCommandExecutor)
	svc := New(action, mockExec)

	stdout := bytes.NewBuffer(nil)
	stderr := bytes.NewBuffer(nil)
	cmdErr := fmt.Errorf("command execution failed")

	mockExec.On("ExecReturnOutput", mock.Anything).Return(*stdout, *stderr, cmdErr).Once()

	// Act
	err := svc.CheckBrokerReadiness()

	// Assert
	assert.Error(t, err)
	assert.Equal(t, errors.KafkaNotReady(cmdErr), err)
	mockExec.AssertExpectations(t)
}

func TestCheckBrokerReadiness_StderrPresent(t *testing.T) {
	// Arrange
	action := testhelpers.NewMockAction()
	mockExec := new(testhelpers.MockCommandExecutor)
	svc := New(action, mockExec)

	stdout := bytes.NewBuffer(nil)
	stderr := bytes.NewBufferString("some error")

	mockExec.On("ExecReturnOutput", mock.Anything).Return(*stdout, *stderr, nil).Once()

	// Act
	err := svc.CheckBrokerReadiness()

	// Assert
	assert.Error(t, err)
	assert.Equal(t, errors.KafkaNotReady(nil), err)
	mockExec.AssertExpectations(t)
}

func TestCheckBrokerReadiness_EmptyStdout(t *testing.T) {
	// Arrange
	action := testhelpers.NewMockAction()
	mockExec := new(testhelpers.MockCommandExecutor)
	svc := New(action, mockExec)

	stdout := bytes.NewBuffer(nil)
	stderr := bytes.NewBuffer(nil)

	mockExec.On("ExecReturnOutput", mock.Anything).Return(*stdout, *stderr, nil).Once()

	// Act
	err := svc.CheckBrokerReadiness()

	// Assert
	assert.Error(t, err)
	assert.Equal(t, errors.KafkaBrokerAPIFailed(), err)
	mockExec.AssertExpectations(t)
}
