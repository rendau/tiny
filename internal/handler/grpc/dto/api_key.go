package dto

import (
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	domainModel "github.com/rendau/tiny/internal/domain/apikey/model"
	proto "github.com/rendau/tiny/pkg/proto/tiny_v1"
)

// domain → proto (полный хеш ключа наружу не уходит — только 8-значный отпечаток)

func EncodeApiKeyMain(v *domainModel.Main, _ int) *proto.ApiKeyMain {
	if v == nil {
		return nil
	}
	return &proto.ApiKeyMain{
		Id:          v.Id,
		CreatedAt:   timestamppb.New(v.CreatedAt),
		ModifiedAt:  timestamppb.New(v.ModifiedAt),
		Name:        v.Name,
		Fingerprint: v.Fingerprint(),
		LastUsedAt:  encodeApiKeyTime(v.LastUsedAt),
		RevokedAt:   encodeApiKeyTime(v.RevokedAt),
	}
}

func EncodeApiKeyCreated(v *domainModel.Created) *proto.ApiKeyCreateRep {
	if v == nil {
		return nil
	}
	return &proto.ApiKeyCreateRep{
		Id:          v.Id,
		Key:         v.Key,
		Fingerprint: v.Fingerprint,
	}
}

func encodeApiKeyTime(v *time.Time) *timestamppb.Timestamp {
	if v == nil {
		return nil
	}
	return timestamppb.New(*v)
}

// proto → domain

func DecodeApiKeyListReq(v *proto.ApiKeyListReq) *domainModel.ListReq {
	return &domainModel.ListReq{
		ListParams: DecodeListParams(v.GetListParams()),
		Revoked:    v.Revoked,
	}
}

func DecodeApiKeyCreateReq(v *proto.ApiKeyCreateReq) *domainModel.Edit {
	return &domainModel.Edit{
		Name: v.Name,
	}
}

func DecodeApiKeyUpdateReq(v *proto.ApiKeyUpdateReq) *domainModel.Edit {
	return &domainModel.Edit{
		Name: v.Name,
	}
}
