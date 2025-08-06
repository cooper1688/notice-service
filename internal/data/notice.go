package data

import (
	"context"

	"notice-service/internal/biz"

	"github.com/go-kratos/kratos/v2/log"
)

type noticeRepo struct {
	data *Data
	log  *log.Helper
}

// NewGreeterRepo .
func NewNoticeRepo(data *Data, logger log.Logger) biz.NoticeRepo {
	return &noticeRepo{
		data: data,
		log:  log.NewHelper(logger),
	}
}

func (r *noticeRepo) Save(ctx context.Context, g *biz.Notice) (*biz.Notice, error) {
	r.data.db.WithContext(ctx).Create(g)
	return g, nil
}

func (r *noticeRepo) Update(ctx context.Context, g *biz.Notice) (*biz.Notice, error) {
	return g, nil
}

func (r *noticeRepo) FindByID(ctx context.Context, id int64) (*biz.Notice, error) {
	var n biz.Notice
	r.data.db.WithContext(ctx).Where("id = ?", id).First(&n)
	return &n, nil
}

func (r *noticeRepo) ListByHello(context.Context, string) ([]*biz.Notice, error) {
	return nil, nil
}

func (r *noticeRepo) ListAll(context.Context) ([]*biz.Notice, error) {
	return nil, nil
}

func (r *noticeRepo) ListByPage(ctx context.Context, page int32, size int32) []*biz.Notice {
	var n []*biz.Notice
	r.data.db.WithContext(ctx).Order("id desc").Offset(int(page * size)).Limit(int(size)).Find(&n)
	return n
}
