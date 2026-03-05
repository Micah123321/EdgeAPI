// Copyright 2022 GoEdge CDN goedge.cdn@gmail.com. All rights reserved. Official site: https://goedge.cn .
//go:build !plus

package models

import (
	"errors"
	"github.com/iwind/TeaGo/dbs"
	"github.com/iwind/TeaGo/types"
)

func (this *NodeDAO) CountAllAuthorityNodes(tx *dbs.Tx) (int64, error) {
	return this.Query(tx).
		State(NodeStateEnabled).
		Where("clusterId IN (SELECT id FROM " + SharedNodeClusterDAO.Table + " WHERE state=1)").
		Count()
}

func (this *NodeDAO) CheckNodesLimit(tx *dbs.Tx) error {
	maxNodes := int32(0)
	commercialConfig, err := SharedSysSettingDAO.ReadCommercialConfig(tx)
	if err != nil {
		return err
	}
	if commercialConfig != nil {
		maxNodes = commercialConfig.MaxNodes
	}

	// 检查节点数量
	if maxNodes > 0 {
		count, err := this.CountAllAuthorityNodes(tx)
		if err != nil {
			return err
		}
		if count >= int64(maxNodes) {
			return errors.New("超出最大节点数限制：" + types.String(maxNodes) + "，当前已用：" + types.String(count) + "，请调整 commercial.max_nodes 设置。")
		}
	}

	return nil
}
