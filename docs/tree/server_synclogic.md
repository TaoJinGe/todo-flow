# TREE_MAP · server/internal/synclogic

> 覆盖同步冲突决策纯逻辑。修改影响 LWW、墓碑与幂等判定。

server/internal/synclogic/decide.go —— 推送决策：插入/覆盖/删除优先/冲突与重复判定（影响同步正确性）（关联 FLOW_ID：SYNC_PUSH_001）
server/internal/synclogic/decide_test.go —— 决策矩阵表驱动测试（影响回归保护）