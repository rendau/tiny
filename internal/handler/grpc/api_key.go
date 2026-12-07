package grpc

import (
	"context"

	"github.com/samber/lo"
	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/rendau/tiny/internal/handler/grpc/dto"
	usecase "github.com/rendau/tiny/internal/usecase/apikey"
	"github.com/rendau/tiny/pkg/proto/common"
	proto "github.com/rendau/tiny/pkg/proto/tiny_v1"
)

type ApiKey struct {
	proto.UnsafeApiKeyServiceServer
	usecase *usecase.Usecase
}

func NewApiKey(uc *usecase.Usecase) *ApiKey {
	return &ApiKey{usecase: uc}
}

func (h *ApiKey) List(ctx context.Context, req *proto.ApiKeyListReq) (*proto.ApiKeyListRep, error) {
	items, tCount, err := h.usecase.List(ctx, dto.DecodeApiKeyListReq(req))
	if err != nil {
		return nil, err
	}
	return &proto.ApiKeyListRep{
		PaginationInfo: &common.PaginationInfoSt{
			Page:       req.GetListParams().GetPage(),
			PageSize:   req.GetListParams().GetPageSize(),
			TotalCount: tCount,
		},
		Results: lo.Map(items, dto.EncodeApiKeyMain),
	}, nil
}

func (h *ApiKey) Get(ctx context.Context, req *proto.ApiKeyGetReq) (*proto.ApiKeyMain, error) {
	item, err := h.usecase.Get(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	return dto.EncodeApiKeyMain(item, 0), nil
}

func (h *ApiKey) Create(ctx context.Context, req *proto.ApiKeyCreateReq) (*proto.ApiKeyCreateRep, error) {
	created, err := h.usecase.Create(ctx, dto.DecodeApiKeyCreateReq(req))
	if err != nil {
		return nil, err
	}
	return dto.EncodeApiKeyCreated(created), nil
}

func (h *ApiKey) Update(ctx context.Context, req *proto.ApiKeyUpdateReq) (*emptypb.Empty, error) {
	if err := h.usecase.Update(ctx, req.GetId(), dto.DecodeApiKeyUpdateReq(req)); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

func (h *ApiKey) Revoke(ctx context.Context, req *proto.ApiKeyGetReq) (*emptypb.Empty, error) {
	if err := h.usecase.Revoke(ctx, req.GetId()); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}
