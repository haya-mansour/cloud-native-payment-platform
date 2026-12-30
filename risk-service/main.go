package main

import (
	"context"
	"errors"
	"log"
	"net"

	pb "github.com/haya-mansour/cloud-native-payment-platform/risk-service/gen/riskv1"
	"github.com/haya-mansour/cloud-native-payment-platform/risk-service/internal/risk"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type riskServer struct {
	pb.UnimplementedRiskServiceServer
	engine *risk.Engine
}

func (s *riskServer) AssessPayment(
	ctx context.Context,
	req *pb.AssessPaymentRequest,
) (*pb.AssessPaymentResponse, error) {

	if err := ctx.Err(); err != nil {
		return nil, status.FromContextError(err).Err()
	}

	result, err := s.engine.Assess(risk.Payment{
		PaymentID:   req.GetPaymentId(),
		AccountID:   req.GetAccountId(),
		AmountMinor: req.GetAmountMinor(),
		Currency:    req.GetCurrency(),
	})

	if err != nil {
		if errors.Is(err, risk.ErrInvalidPayment) {
			return nil, status.Error(
				codes.InvalidArgument,
				err.Error(),
			)
		}

		return nil, status.Error(
			codes.Internal,
			"Risk assessment failed",
		)
	}

	var decision pb.RiskDecision

	switch result.Decision {
	case risk.Approved:
		decision = pb.RiskDecision_APPROVED
	case risk.Rejected:
		decision = pb.RiskDecision_REJECTED
	default:
		return nil, status.Error(
			codes.Internal,
			"Unknown risk decision",
		)
	}

	return &pb.AssessPaymentResponse{
		Decision: decision,
		Reason:   result.Reason,
	}, nil
}

func main() {
	listener, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatal(err)
	}

	engine := risk.NewEngine(100000)
	server := grpc.NewServer()

	pb.RegisterRiskServiceServer(
		server,
		&riskServer{engine: engine},
	)

	log.Println("Risk Service listening on port 50051")

	if err := server.Serve(listener); err != nil {
		log.Fatal(err)
	}
}
