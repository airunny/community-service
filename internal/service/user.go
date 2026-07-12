package service

import (
	"context"

	v1 "git.kuainiujinke.com/ma/channel-service/api/v1"
)

func (s *Service) AttachUserInfo(ctx context.Context, in *v1.AttachUserInfoRequest) (*v1.AttachUserInfoReply, error) {
	return &v1.AttachUserInfoReply{}, nil
}

func (s *Service) Login(ctx context.Context, in *v1.LoginRequest) (*v1.TokenInfo, error) {
	return &v1.TokenInfo{}, nil
}

func (s *Service) RefreshToken(ctx context.Context, in *v1.RefreshTokenRequest) (*v1.TokenInfo, error) {
	return &v1.TokenInfo{}, nil
}

func (s *Service) UserInfo(ctx context.Context, in *v1.EmptyRequest) (*v1.UserInfoReply, error) {
	return &v1.UserInfoReply{}, nil
}
