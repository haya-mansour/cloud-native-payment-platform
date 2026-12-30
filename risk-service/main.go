package main

import (
	"context"
	"log"
	"net"

	pb "github.com/haya-mansour/cloud-native-payment-platform/risk-service/gen/riskv1"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type riskServer struct {
	pb.UnimplementedRiskServiceServer
}

func (s *riskServer) AssessPayment(
	ctx context.Context,
	req *pb.AssessPaymentRequest,
) (*pb.AssessPaymentResponse, error) {

	if req.GetAmountMinor() <= 0 ||
		req.GetPaymentId() == "" ||
		req.GetAccountId() == "" {
		return nil, status.Error(
			codes.InvalidArgument,
			"Invalid payment request",
		)
	}

	if req.GetCurrency() != "EUR" {
		return &pb.AssessPaymentResponse{
			Decision: pb.RiskDecision_REJECTED,
			Reason:   "Demo supports EUR only",
		}, nil
	}

	if req.GetAmountMinor() > 100000 {
		return &pb.AssessPaymentResponse{
			Decision: pb.RiskDecision_REJECTED,
			Reason:   "Payment exceeds demo risk threshold",
		}, nil
	}

	return &pb.AssessPaymentResponse{
		Decision: pb.RiskDecision_APPROVED,
		Reason:   "Risk assessment passed",
	}, nil
}

func main() {
	listener, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatal(err)
	}

	server := grpc.NewServer()

	pb.RegisterRiskServiceServer(
		server,
		&riskServer{},
	)

	log.Println("Risk Service listening on port 50051")

	if err := server.Serve(listener); err != nil {
		log.Fatal(err)
	}
}
