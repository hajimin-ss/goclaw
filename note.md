# process1
1. 实现了简单的ReAct：Reason（思考）-Act（行动）-Observe（观察）的无限循环
2. harness工程：定义了schema，隔绝了外部大模型sdk和底层工具代码的依赖
3. 物理边界（workdir）：显式绑定工作区，安全的设计理念

# fast-and-slow

1. 致命规律，工具狂热：When tools are available, models tend to act quickly rather than think
   deeply.”
   （当⼯具可⽤时，模型倾向于迅速采取⾏动，⽽不是深⼊思考。）
即便是在系统提示词里面约束也无济于事，只能用架构锁住：two-stage-react
   ![img.png](img.png)
2. 我们目前在 AgentEngine 中引入的 EnableThinking 是一个静态的全局开关。

只要在启动时传了 true，大模型在未来的几十轮（Turn）交互中，每一轮都必须先被关进“小黑屋”强制做一次纯文本的推理与规划（Phase 1），然后再去执行动作（Phase 2）。

对于诸如“帮我写一个 Web 服务器”这样复杂的开局任务，强制慢思考确实能极大地提升成功率。但是，当任务进行到中后期，大模型仅仅只是需要逐个完成一些简单微小的任务时，强制它做一次慢思考，不仅显得极其啰嗦，还会白白浪费大量的 API Token 成本和响应时间。

那么，如何才能让大模型在宏观上拥有长程的规划能力，而在微观执行上又能在简单任务时做到“免思考、极速响应”呢？