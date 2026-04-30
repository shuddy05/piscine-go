package piscine

func BTreeTransplant(root, node, rplc *TreeNode) *TreeNode {
	if rplc != nil {
		rplc.Parent = node.Parent
	}
	if node.Parent == nil {
		// node is the root
		root = rplc
	} else if node == node.Parent.Left {
		node.Parent.Left = rplc
	} else {
		node.Parent.Right = rplc
	}
	return root
}
