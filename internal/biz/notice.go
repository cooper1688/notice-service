package biz

import (
	"context"
	v1 "notice-service/api/notice_user/v1"
	"time"

	"github.com/go-kratos/kratos/v2/log"
)

// Greeter is a Greeter model.
type Notice struct {
	Id        int64
	UserId    int64
	Title     string
	ExpiredAt time.Time
}

func (Notice) TableName() string {
	return "notice"
}

type NoticeRepo interface {
	Save(context.Context, *Notice) (*Notice, error)
	Update(context.Context, *Notice) (*Notice, error)
	FindByID(context.Context, int64) (*Notice, error)
	ListByHello(context.Context, string) ([]*Notice, error)
	ListAll(context.Context) ([]*Notice, error)
	ListByPage(ctx context.Context, page int32, size int32) []*Notice
}

type NoticeUsecase struct {
	repo       NoticeRepo
	log        *log.Helper
	noticeUser v1.NoticeUserClient
}

// NewGreeterUsecase new a Greeter usecase.
func NewNoticeUsecase(repo NoticeRepo, logger log.Logger, noticeUser v1.NoticeUserClient) *NoticeUsecase {
	return &NoticeUsecase{repo: repo, log: log.NewHelper(logger), noticeUser: noticeUser}
}

// CreateGreeter creates a Greeter, and returns the new Greeter.
func (uc *NoticeUsecase) CreateNotice(ctx context.Context, g *Notice) (*Notice, error) {
	user, err := uc.noticeUser.GetNoticeUser(ctx, &v1.GetNoticeUserRequest{Id: g.UserId})
	if err != nil {
		return nil, err
	}
	g.UserId = user.Id
	uc.log.WithContext(ctx).Infof("CreateNotice: %#v", g)
	return uc.repo.Save(ctx, g)
}

func (uc *NoticeUsecase) GetNotice(ctx context.Context, id int64) (*Notice, error) {
	return uc.repo.FindByID(ctx, id)
}

func (uc *NoticeUsecase) ListNotice(ctx context.Context, page int32, size int32) []*Notice {
	return uc.repo.ListByPage(ctx, page, size)
}
