// Copyright 2021 GoEdge CDN goedge.cdn@gmail.com. All rights reserved.
//go:build !plus

package services

import (
	"context"
	"github.com/TeaOSLab/EdgeAPI/internal/db/models"
	"github.com/TeaOSLab/EdgeCommon/pkg/rpc/pb"
	"github.com/iwind/TeaGo/types"
)

// PlanService 套餐相关服务
type PlanService struct {
	BaseService
}

// CreatePlan 创建套餐
func (this *PlanService) CreatePlan(ctx context.Context, req *pb.CreatePlanRequest) (*pb.CreatePlanResponse, error) {
	_, err := this.ValidateAdmin(ctx)
	if err != nil {
		return nil, err
	}

	tx := this.NullTx()
	op := models.NewPlanOperator()
	op.Name = req.Name
	op.Description = req.Description
	op.ClusterId = req.ClusterId
	op.TrafficLimit = req.TrafficLimitJSON
	op.BandwidthLimitPerNode = req.BandwidthLimitPerNodeJSON
	op.HasFullFeatures = req.HasFullFeatures
	op.Features = req.FeaturesJSON
	op.PriceType = req.PriceType
	op.TrafficPrice = req.TrafficPriceJSON
	op.BandwidthPrice = req.BandwidthPriceJSON
	op.MonthlyPrice = req.MonthlyPrice
	op.SeasonallyPrice = req.SeasonallyPrice
	op.YearlyPrice = req.YearlyPrice
	op.TotalServers = req.TotalServers
	op.TotalServerNamesPerServer = req.TotalServerNamesPerServer
	op.TotalServerNames = req.TotalServerNames
	op.DailyRequests = req.DailyRequests
	op.MonthlyRequests = req.MonthlyRequests
	op.DailyWebsocketConnections = req.DailyWebsocketConnections
	op.MonthlyWebsocketConnections = req.MonthlyWebsocketConnections
	op.MaxUploadSize = req.MaxUploadSizeJSON
	op.IsOn = true
	op.State = models.PlanStateEnabled

	planId, err := models.SharedPlanDAO.SaveInt64(tx, op)
	if err != nil {
		return nil, err
	}

	return &pb.CreatePlanResponse{PlanId: planId}, nil
}

// UpdatePlan 修改套餐
func (this *PlanService) UpdatePlan(ctx context.Context, req *pb.UpdatePlanRequest) (*pb.RPCSuccess, error) {
	_, err := this.ValidateAdmin(ctx)
	if err != nil {
		return nil, err
	}

	tx := this.NullTx()
	oldClusterId, err := models.SharedPlanDAO.FindPlanClusterId(tx, req.PlanId)
	if err != nil {
		return nil, err
	}

	op := models.NewPlanOperator()
	op.Id = req.PlanId
	op.Name = req.Name
	op.Description = req.Description
	op.IsOn = req.IsOn
	op.ClusterId = req.ClusterId
	op.TrafficLimit = req.TrafficLimitJSON
	op.BandwidthLimitPerNode = req.BandwidthLimitPerNodeJSON
	op.HasFullFeatures = req.HasFullFeatures
	op.Features = req.FeaturesJSON
	op.PriceType = req.PriceType
	op.TrafficPrice = req.TrafficPriceJSON
	op.BandwidthPrice = req.BandwidthPriceJSON
	op.MonthlyPrice = req.MonthlyPrice
	op.SeasonallyPrice = req.SeasonallyPrice
	op.YearlyPrice = req.YearlyPrice
	op.TotalServers = req.TotalServers
	op.TotalServerNamesPerServer = req.TotalServerNamesPerServer
	op.TotalServerNames = req.TotalServerNames
	op.DailyRequests = req.DailyRequests
	op.MonthlyRequests = req.MonthlyRequests
	op.DailyWebsocketConnections = req.DailyWebsocketConnections
	op.MonthlyWebsocketConnections = req.MonthlyWebsocketConnections
	op.MaxUploadSize = req.MaxUploadSizeJSON
	err = models.SharedPlanDAO.Save(tx, op)
	if err != nil {
		return nil, err
	}

	if oldClusterId != req.ClusterId {
		err = models.SharedServerDAO.UpdateServersClusterIdWithPlanId(tx, req.PlanId, req.ClusterId)
		if err != nil {
			return nil, err
		}
	}

	return this.Success()
}

// DeletePlan 删除套餐
func (this *PlanService) DeletePlan(ctx context.Context, req *pb.DeletePlanRequest) (*pb.RPCSuccess, error) {
	_, err := this.ValidateAdmin(ctx)
	if err != nil {
		return nil, err
	}

	tx := this.NullTx()
	err = models.SharedPlanDAO.DisablePlan(tx, req.PlanId)
	if err != nil {
		return nil, err
	}
	return this.Success()
}

// FindEnabledPlan 查找单个套餐
func (this *PlanService) FindEnabledPlan(ctx context.Context, req *pb.FindEnabledPlanRequest) (*pb.FindEnabledPlanResponse, error) {
	_, _, err := this.ValidateAdminAndUser(ctx, false)
	if err != nil {
		return nil, err
	}

	tx := this.NullTx()
	plan, err := models.SharedPlanDAO.FindEnabledPlan(tx, req.PlanId, nil)
	if err != nil {
		return nil, err
	}
	return &pb.FindEnabledPlanResponse{Plan: convertPlanToPB(plan)}, nil
}

// FindBasicPlan 查找套餐基本信息
func (this *PlanService) FindBasicPlan(ctx context.Context, req *pb.FindBasicPlanRequest) (*pb.FindBasicPlanResponse, error) {
	resp, err := this.FindEnabledPlan(ctx, &pb.FindEnabledPlanRequest{PlanId: req.PlanId})
	if err != nil {
		return nil, err
	}
	return &pb.FindBasicPlanResponse{Plan: resp.Plan}, nil
}

// CountAllEnabledPlans 计算套餐数量
func (this *PlanService) CountAllEnabledPlans(ctx context.Context, req *pb.CountAllEnabledPlansRequest) (*pb.RPCCountResponse, error) {
	_, err := this.ValidateAdmin(ctx)
	if err != nil {
		return nil, err
	}

	tx := this.NullTx()
	count, err := models.SharedPlanDAO.CountAllEnabledPlans(tx)
	if err != nil {
		return nil, err
	}
	return this.SuccessCount(count)
}

// ListEnabledPlans 列出单页套餐
func (this *PlanService) ListEnabledPlans(ctx context.Context, req *pb.ListEnabledPlansRequest) (*pb.ListEnabledPlansResponse, error) {
	_, err := this.ValidateAdmin(ctx)
	if err != nil {
		return nil, err
	}

	tx := this.NullTx()
	plans, err := models.SharedPlanDAO.ListEnabledPlans(tx, req.Offset, req.Size)
	if err != nil {
		return nil, err
	}

	result := make([]*pb.Plan, 0, len(plans))
	for _, plan := range plans {
		result = append(result, convertPlanToPB(plan))
	}
	return &pb.ListEnabledPlansResponse{Plans: result}, nil
}

// SortPlans 对套餐进行排序
func (this *PlanService) SortPlans(ctx context.Context, req *pb.SortPlansRequest) (*pb.RPCSuccess, error) {
	_, err := this.ValidateAdmin(ctx)
	if err != nil {
		return nil, err
	}

	tx := this.NullTx()
	err = models.SharedPlanDAO.SortPlans(tx, req.PlanIds)
	if err != nil {
		return nil, err
	}
	return this.Success()
}

// FindAllAvailablePlans 列出所有可用的套餐
func (this *PlanService) FindAllAvailablePlans(ctx context.Context, req *pb.FindAllAvailablePlansRequest) (*pb.FindAllAvailablePlansResponse, error) {
	_, _, err := this.ValidateAdminAndUser(ctx, false)
	if err != nil {
		return nil, err
	}

	tx := this.NullTx()
	plans, err := models.SharedPlanDAO.FindAllEnabledPlans(tx)
	if err != nil {
		return nil, err
	}

	result := make([]*pb.Plan, 0, len(plans))
	for _, plan := range plans {
		if !plan.IsOn {
			continue
		}
		result = append(result, convertPlanToPB(plan))
	}
	return &pb.FindAllAvailablePlansResponse{Plans: result}, nil
}

// FindAllAvailableBasicPlans 列出所有可用的套餐的基本信息
func (this *PlanService) FindAllAvailableBasicPlans(ctx context.Context, req *pb.FindAllAvailableBasicPlansRequest) (*pb.FindAllAvailableBasicPlansResponse, error) {
	resp, err := this.FindAllAvailablePlans(ctx, &pb.FindAllAvailablePlansRequest{})
	if err != nil {
		return nil, err
	}
	return &pb.FindAllAvailableBasicPlansResponse{Plans: resp.Plans}, nil
}

func convertPlanToPB(plan *models.Plan) *pb.Plan {
	if plan == nil {
		return nil
	}

	return &pb.Plan{
		Id:                          int64(plan.Id),
		IsOn:                        plan.IsOn,
		Name:                        plan.Name,
		Description:                 plan.Description,
		ClusterId:                   int64(plan.ClusterId),
		TrafficLimitJSON:            plan.TrafficLimit,
		BandwidthLimitPerNodeJSON:   plan.BandwidthLimitPerNode,
		HasFullFeatures:             plan.HasFullFeatures,
		FeaturesJSON:                plan.Features,
		PriceType:                   plan.PriceType,
		TrafficPriceJSON:            plan.TrafficPrice,
		BandwidthPriceJSON:          plan.BandwidthPrice,
		MonthlyPrice:                plan.MonthlyPrice,
		SeasonallyPrice:             plan.SeasonallyPrice,
		YearlyPrice:                 plan.YearlyPrice,
		TotalServers:                types.Int32(plan.TotalServers),
		TotalServerNamesPerServer:   types.Int32(plan.TotalServerNamesPerServer),
		TotalServerNames:            types.Int32(plan.TotalServerNames),
		DailyRequests:               int64(plan.DailyRequests),
		MonthlyRequests:             int64(plan.MonthlyRequests),
		DailyWebsocketConnections:   int64(plan.DailyWebsocketConnections),
		MonthlyWebsocketConnections: int64(plan.MonthlyWebsocketConnections),
		MaxUploadSizeJSON:           plan.MaxUploadSize,
	}
}
