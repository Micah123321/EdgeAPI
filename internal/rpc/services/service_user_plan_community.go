// Copyright 2021 GoEdge CDN goedge.cdn@gmail.com. All rights reserved.
//go:build !plus
// +build !plus

package services

import (
	"context"
	"errors"
	"github.com/TeaOSLab/EdgeAPI/internal/db/models"
	"github.com/TeaOSLab/EdgeCommon/pkg/rpc/pb"
	"time"
)

// UserPlanService 用户购买的套餐
type UserPlanService struct {
	BaseService
}

// CreateUserPlan 添加已购套餐
func (this *UserPlanService) BuyUserPlan(ctx context.Context, req *pb.BuyUserPlanRequest) (*pb.BuyUserPlanResponse, error) {
	_, userId, err := this.ValidateAdminAndUser(ctx, false)
	if err != nil {
		return nil, err
	}
	if userId > 0 {
		req.UserId = userId
	}
	if req.UserId <= 0 {
		return nil, errors.New("invalid userId")
	}

	tx := this.NullTx()
	plan, err := models.SharedPlanDAO.FindEnabledPlan(tx, req.PlanId, nil)
	if err != nil {
		return nil, err
	}
	if plan == nil || !plan.IsOn {
		return nil, errors.New("can not find available plan")
	}

	dayTo := req.DayTo
	if len(dayTo) == 0 {
		dayTo = calcPlanDayTo(time.Now(), req.Period, req.CountPeriod)
	}
	if len(dayTo) == 0 {
		dayTo = models.DefaultUserPlanMaxDay
	}

	name := req.Name
	if len(name) == 0 {
		name = plan.Name
	}

	userPlanId, err := models.SharedUserPlanDAO.CreateUserPlan(tx, req.UserId, req.PlanId, name, dayTo)
	if err != nil {
		return nil, err
	}
	return &pb.BuyUserPlanResponse{UserPlanId: userPlanId}, nil
}

// RenewUserPlan 续费套餐
func (this *UserPlanService) RenewUserPlan(ctx context.Context, req *pb.RenewUserPlanRequest) (*pb.RPCSuccess, error) {
	_, userId, err := this.ValidateAdminAndUser(ctx, false)
	if err != nil {
		return nil, err
	}

	tx := this.NullTx()
	userPlan, err := models.SharedUserPlanDAO.FindEnabledUserPlan(tx, req.UserPlanId, nil)
	if err != nil {
		return nil, err
	}
	if userPlan == nil {
		return nil, errors.New("can not find user plan")
	}
	if userId > 0 && int64(userPlan.UserId) != userId {
		return nil, this.PermissionError()
	}

	dayTo := req.DayTo
	if len(dayTo) == 0 {
		baseTime := time.Now()
		if len(userPlan.DayTo) > 0 {
			expiresAt, err := time.Parse("2006-01-02", userPlan.DayTo)
			if err == nil && expiresAt.After(baseTime) {
				baseTime = expiresAt
			}
		}
		dayTo = calcPlanDayTo(baseTime, req.Period, req.CountPeriod)
	}
	if len(dayTo) == 0 {
		return nil, errors.New("invalid dayTo")
	}

	err = models.SharedUserPlanDAO.UpdateUserPlanDayTo(tx, req.UserPlanId, dayTo)
	if err != nil {
		return nil, err
	}
	return this.Success()
}

// FindEnabledUserPlan 查找单个已购套餐信息
func (this *UserPlanService) FindEnabledUserPlan(ctx context.Context, req *pb.FindEnabledUserPlanRequest) (*pb.FindEnabledUserPlanResponse, error) {
	_, userId, err := this.ValidateAdminAndUser(ctx, false)
	if err != nil {
		return nil, err
	}

	tx := this.NullTx()
	userPlan, err := models.SharedUserPlanDAO.FindEnabledUserPlan(tx, req.UserPlanId, nil)
	if err != nil {
		return nil, err
	}
	if userPlan == nil {
		return &pb.FindEnabledUserPlanResponse{UserPlan: nil}, nil
	}
	if userId > 0 && int64(userPlan.UserId) != userId {
		return nil, this.PermissionError()
	}

	plan, err := models.SharedPlanDAO.FindEnabledPlan(tx, int64(userPlan.PlanId), nil)
	if err != nil {
		return nil, err
	}
	return &pb.FindEnabledUserPlanResponse{UserPlan: convertUserPlanToPB(userPlan, plan, nil)}, nil
}

// UpdateUserPlan 修改已购套餐
func (this *UserPlanService) UpdateUserPlan(ctx context.Context, req *pb.UpdateUserPlanRequest) (*pb.RPCSuccess, error) {
	_, err := this.ValidateAdmin(ctx)
	if err != nil {
		return nil, err
	}

	tx := this.NullTx()
	err = models.SharedUserPlanDAO.UpdateUserPlan(tx, req.UserPlanId, req.PlanId, req.Name, req.DayTo, req.IsOn)
	if err != nil {
		return nil, err
	}
	return this.Success()
}

// DeleteUserPlan 删除已购套餐
func (this *UserPlanService) DeleteUserPlan(ctx context.Context, req *pb.DeleteUserPlanRequest) (*pb.RPCSuccess, error) {
	_, err := this.ValidateAdmin(ctx)
	if err != nil {
		return nil, err
	}

	tx := this.NullTx()
	err = models.SharedUserPlanDAO.DisableUserPlan(tx, req.UserPlanId)
	if err != nil {
		return nil, err
	}
	return this.Success()
}

// CountAllEnabledUserPlans 计算已购套餐数
func (this *UserPlanService) CountAllEnabledUserPlans(ctx context.Context, req *pb.CountAllEnabledUserPlansRequest) (*pb.RPCCountResponse, error) {
	_, userId, err := this.ValidateAdminAndUser(ctx, false)
	if err != nil {
		return nil, err
	}
	if userId > 0 {
		req.UserId = userId
	}

	tx := this.NullTx()
	count, err := models.SharedUserPlanDAO.CountAllEnabledUserPlans(tx, req.UserId, req.IsAvailable, req.IsExpired, req.ExpiringDays)
	if err != nil {
		return nil, err
	}
	return this.SuccessCount(count)
}

// ListEnabledUserPlans 列出单页已购套餐
func (this *UserPlanService) ListEnabledUserPlans(ctx context.Context, req *pb.ListEnabledUserPlansRequest) (*pb.ListEnabledUserPlansResponse, error) {
	_, userId, err := this.ValidateAdminAndUser(ctx, false)
	if err != nil {
		return nil, err
	}
	if userId > 0 {
		req.UserId = userId
	}

	tx := this.NullTx()
	userPlans, err := models.SharedUserPlanDAO.ListEnabledUserPlans(tx, req.UserId, req.IsAvailable, req.IsExpired, req.ExpiringDays, req.Offset, req.Size)
	if err != nil {
		return nil, err
	}

	result := make([]*pb.UserPlan, 0, len(userPlans))
	for _, userPlan := range userPlans {
		plan, err := models.SharedPlanDAO.FindEnabledPlan(tx, int64(userPlan.PlanId), nil)
		if err != nil {
			return nil, err
		}
		result = append(result, convertUserPlanToPB(userPlan, plan, nil))
	}
	return &pb.ListEnabledUserPlansResponse{UserPlans: result}, nil
}

// FindAllEnabledUserPlansForServer 查找所有服务可用的套餐
func (this *UserPlanService) FindAllEnabledUserPlansForServer(ctx context.Context, req *pb.FindAllEnabledUserPlansForServerRequest) (*pb.FindAllEnabledUserPlansForServerResponse, error) {
	_, userId, err := this.ValidateAdminAndUser(ctx, false)
	if err != nil {
		return nil, err
	}
	if userId > 0 {
		req.UserId = userId
	}

	tx := this.NullTx()
	userPlans, err := models.SharedUserPlanDAO.FindAllEnabledPlansForServer(tx, req.UserId, req.ServerId)
	if err != nil {
		return nil, err
	}

	result := make([]*pb.UserPlan, 0, len(userPlans))
	for _, userPlan := range userPlans {
		plan, err := models.SharedPlanDAO.FindEnabledPlan(tx, int64(userPlan.PlanId), nil)
		if err != nil {
			return nil, err
		}
		if plan == nil || !plan.IsOn {
			continue
		}

		usedServerId, err := models.SharedServerDAO.FindEnabledServerIdWithUserPlanId(tx, int64(userPlan.Id))
		if err != nil {
			return nil, err
		}
		if usedServerId > 0 && usedServerId != req.ServerId {
			continue
		}

		result = append(result, convertUserPlanToPB(userPlan, plan, nil))
	}

	return &pb.FindAllEnabledUserPlansForServerResponse{UserPlans: result}, nil
}

func convertUserPlanToPB(userPlan *models.UserPlan, plan *models.Plan, servers []*pb.Server) *pb.UserPlan {
	if userPlan == nil {
		return nil
	}

	return &pb.UserPlan{
		Id:      int64(userPlan.Id),
		UserId:  int64(userPlan.UserId),
		PlanId:  int64(userPlan.PlanId),
		IsOn:    userPlan.IsOn,
		DayTo:   userPlan.DayTo,
		Name:    userPlan.Name,
		Plan:    convertPlanToPB(plan),
		Servers: servers,
	}
}

func calcPlanDayTo(baseTime time.Time, period string, countPeriod int32) string {
	if countPeriod <= 0 {
		countPeriod = 1
	}

	switch period {
	case "monthly":
		return baseTime.AddDate(0, int(countPeriod), 0).Format("2006-01-02")
	case "seasonally":
		return baseTime.AddDate(0, int(countPeriod)*3, 0).Format("2006-01-02")
	case "yearly":
		return baseTime.AddDate(int(countPeriod), 0, 0).Format("2006-01-02")
	case "forever":
		return models.DefaultUserPlanMaxDay
	default:
		return ""
	}
}
