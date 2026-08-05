# 1. 实现了简单的ReAct：Reason（思考）-Act（行动）-Observe（观察）的无限循环
# 2.harness工程：定义了schema，隔绝了外部大模型sdk和底层工具代码的依赖
# 3.物理边界（workdir）：显式绑定工作区，安全的设计理念