package tools

import (
	"golang-pos-mongo-backend/backend/dto"
	"sort"
)

func BuildSortedTree(data []dto.SysMenuChildrens) []*dto.SysMenuChildrens {
	nodeMap := make(map[string]*dto.SysMenuChildrens, len(data))

	for i := range data {
		item := data[i]
		item.Childrens = []*dto.SysMenuChildrens{} // 初始化空 Slice
		nodeMap[item.ID.Hex()] = &item
	}

	var tree []*dto.SysMenuChildrens

	for _, item := range data {
		current := nodeMap[item.ID.Hex()]
		if item.MainId != "" {
			if parent, exists := nodeMap[item.MainId]; exists {
				parent.Childrens = append(parent.Childrens, current)
			} else {
				tree = append(tree, current)
			}
		} else {
			tree = append(tree, current)
		}
	}

	var sortTree func(nodes []*dto.SysMenuChildrens)
	sortTree = func(nodes []*dto.SysMenuChildrens) {
		sort.Slice(nodes, func(i, j int) bool {
			return nodes[i].Sort < nodes[j].Sort
		})

		for _, node := range nodes {
			if len(node.Childrens) > 0 {
				sortTree(node.Childrens)
			}
		}
	}

	sortTree(tree)
	return tree
}
