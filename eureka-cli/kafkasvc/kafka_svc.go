package kafkasvc

import (
	"fmt"
	"log/slog"
	"os/exec"

	"github.com/folio-org/eureka-setup/eureka-cli/action"
	"github.com/folio-org/eureka-setup/eureka-cli/constant"
	"github.com/folio-org/eureka-setup/eureka-cli/errors"
	"github.com/folio-org/eureka-setup/eureka-cli/execsvc"
)

// KafkaProcessor defines the interface for Kafka service operations
type KafkaProcessor interface {
	CheckBrokerReadiness() error
}

// KafkaSvc provides functionality for Kafka health checks
type KafkaSvc struct {
	Action  *action.Action
	ExecSvc execsvc.CommandRunner
}

// New creates a new KafkaSvc instance
func New(action *action.Action, execSvc execsvc.CommandRunner) *KafkaSvc {
	return &KafkaSvc{
		Action:  action,
		ExecSvc: execSvc,
	}
}

func (ks *KafkaSvc) CheckBrokerReadiness() error {
	kafkaCmd := fmt.Sprintf("timeout 30s kafka-broker-api-versions.sh --bootstrap-server %s", constant.KafkaTCP)
	stdout, stderr, err := ks.ExecSvc.ExecReturnOutput(exec.Command("docker", "exec", "-i", "kafka-tools", "bash", "-c", kafkaCmd))
	if err != nil || stderr.Len() > 0 {
		return errors.KafkaNotReady(err)
	}
	if stdout.Len() == 0 {
		return errors.KafkaBrokerAPIFailed()
	}
	slog.Info(ks.Action.Name, "text", "Broker is ready and accessible")

	return nil
}
