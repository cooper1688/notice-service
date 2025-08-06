package service

import (
	"context"
	"google.golang.org/protobuf/types/known/timestamppb"
	"notice-service/internal/biz"

	pb "notice-service/api/notice"
)

type NoticeService struct {
	pb.UnimplementedNoticeServer
	uc *biz.NoticeUsecase
}

func NewNoticeService(uc *biz.NoticeUsecase) *NoticeService {
	return &NoticeService{uc: uc}
}

func (s *NoticeService) CreateNotice(ctx context.Context, req *pb.CreateNoticeRequest) (*pb.CreateNoticeReply, error) {
	notice, err := s.uc.CreateNotice(ctx, &biz.Notice{Title: req.Title, UserId: req.UserId, ExpiredAt: req.ExpiredAt.AsTime()})
	if err != nil {
		return nil, err
	}
	return &pb.CreateNoticeReply{NoticeId: notice.Id}, nil
}
func (s *NoticeService) UpdateNotice(ctx context.Context, req *pb.UpdateNoticeRequest) (*pb.UpdateNoticeReply, error) {
	return &pb.UpdateNoticeReply{}, nil
}
func (s *NoticeService) DeleteNotice(ctx context.Context, req *pb.DeleteNoticeRequest) (*pb.DeleteNoticeReply, error) {
	return &pb.DeleteNoticeReply{}, nil
}
func (s *NoticeService) GetNotice(ctx context.Context, req *pb.GetNoticeRequest) (*pb.GetNoticeReply, error) {
	notice, err := s.uc.GetNotice(ctx, req.NoticeId)
	if err != nil {
		return nil, err
	}
	return &pb.GetNoticeReply{
		NoticeId:  notice.Id,
		Title:     notice.Title,
		UserId:    notice.UserId,
		ExpiredAt: timestamppb.New(notice.ExpiredAt),
	}, nil
}
func (s *NoticeService) ListNotice(ctx context.Context, req *pb.ListNoticeRequest) (*pb.ListNoticeReply, error) {
	listNotice := s.uc.ListNotice(ctx, req.Page, req.PageSize)
	listNoticeReply := make([]*pb.GetNoticeReply, len(listNotice))
	for i, notice := range listNotice {
		listNoticeReply[i] = &pb.GetNoticeReply{
			NoticeId:  notice.Id,
			Title:     notice.Title,
			UserId:    notice.UserId,
			ExpiredAt: timestamppb.New(notice.ExpiredAt),
		}
	}
	return &pb.ListNoticeReply{
		Notices: listNoticeReply,
	}, nil
}
