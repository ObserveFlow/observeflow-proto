// Code generated for gRPC. DO NOT EDIT.
// source: observeflow/v1/observeflow.proto

package observeflowv1

import (
	context "context"

	grpc "google.golang.org/grpc"
	codes "google.golang.org/grpc/codes"
	status "google.golang.org/grpc/status"
)

// ObserveFlowServiceClient is the client API for ObserveFlowService service.
type ObserveFlowServiceClient interface {
	Notify(ctx context.Context, in *NotifyRequest, opts ...grpc.CallOption) (*NotifyResponse, error)
}

type observeFlowServiceClient struct {
	cc grpc.ClientConnInterface
}

func NewObserveFlowServiceClient(cc grpc.ClientConnInterface) ObserveFlowServiceClient {
	return &observeFlowServiceClient{cc}
}

func (c *observeFlowServiceClient) Notify(ctx context.Context, in *NotifyRequest, opts ...grpc.CallOption) (*NotifyResponse, error) {
	out := new(NotifyResponse)
	err := c.cc.Invoke(ctx, ObserveFlowService_Notify_FullMethodName, in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

// ObserveFlowServiceServer is the server API for ObserveFlowService service.
// All implementations must embed UnimplementedObserveFlowServiceServer
// for forward compatibility.
type ObserveFlowServiceServer interface {
	Notify(context.Context, *NotifyRequest) (*NotifyResponse, error)
	mustEmbedUnimplementedObserveFlowServiceServer()
}

// UnimplementedObserveFlowServiceServer must be embedded to have
// forward compatible implementations.
type UnimplementedObserveFlowServiceServer struct{}

func (UnimplementedObserveFlowServiceServer) Notify(context.Context, *NotifyRequest) (*NotifyResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method Notify not implemented")
}

func (UnimplementedObserveFlowServiceServer) mustEmbedUnimplementedObserveFlowServiceServer() {}

// UnsafeObserveFlowServiceServer may be embedded to opt out of forward compatibility for this service.
type UnsafeObserveFlowServiceServer interface {
	mustEmbedUnimplementedObserveFlowServiceServer()
}

func RegisterObserveFlowServiceServer(s grpc.ServiceRegistrar, srv ObserveFlowServiceServer) {
	s.RegisterService(&ObserveFlowService_ServiceDesc, srv)
}

func _ObserveFlowService_Notify_Handler(srv any, ctx context.Context, dec func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
	in := new(NotifyRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(ObserveFlowServiceServer).Notify(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: ObserveFlowService_Notify_FullMethodName,
	}
	handler := func(ctx context.Context, req any) (any, error) {
		return srv.(ObserveFlowServiceServer).Notify(ctx, req.(*NotifyRequest))
	}
	return interceptor(ctx, in, info, handler)
}

const ObserveFlowService_Notify_FullMethodName = "/observeflow.v1.ObserveFlowService/Notify"

// ObserveFlowService_ServiceDesc is the grpc.ServiceDesc for ObserveFlowService service.
var ObserveFlowService_ServiceDesc = grpc.ServiceDesc{
	ServiceName: "observeflow.v1.ObserveFlowService",
	HandlerType: (*ObserveFlowServiceServer)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "Notify",
			Handler:    _ObserveFlowService_Notify_Handler,
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "observeflow/v1/observeflow.proto",
}