---
id: ch0
order: 0
number: '00'
section: 入门
title: AI 是什么
subtitle: 从程序、机器学习到语言模型
level: 入门
duration: 10
prereq: []
source: v1/01-math.html
labs: []
---

<h3>先打个比方</h3>
        <p>你用计算器算 1+1，它永远等于 2——这是<strong>普通程序</strong>，人把规则写死，机器照着执行。</p>
        <p>但如果你给机器看一万张猫的照片，它自己总结出「猫有尖耳朵、胡须、四条腿」的规律，再给它一张新照片，它能判断「这是猫」——这就是<strong>机器学习</strong>，机器从数据里自己找规律。</p>
        <p>大模型就是机器学习的一种：给它看海量的文字，它自己学会「下一个字该接什么」，于是就能聊天、写文章、写代码。</p>

        <h3>到底在说什么</h3>
        <p>从大到小，这几个概念的关系是：</p>
        <div class="callout callout-tip">
          <div class="callout-title">AI 的家族树</div>
          AI（人工智能） ⊃ 机器学习（让机器从数据中学） ⊃ 深度学习（用多层神经网络学） ⊃ 大语言模型（用海量文字训练的深度学习模型）
        </div>
        <p><strong>大模型的本质只有一句话</strong>：给它前面的文字，它预测下一个字最可能是什么。反复预测，就生成了一段完整的话。</p>
        <p>比如输入「今天天气真」，模型算出下一个字的概率：「好」60%、「热」20%、「冷」5%……它挑概率最高的「好」，然后输入变成「今天天气真好」，再猜下一个字。</p>

        <h3>3 分钟数学速览</h3>
        <p>别慌，不需要你会算，只要知道这几个词在说什么就行：</p>
        <ul>
          <li><strong>向量</strong>：就是一串数字。比如「[0.2, -0.5, 0.8]」是一个 3 维向量。大模型里一个词就用一串数字表示，数字越多，描述越精细。</li>
          <li><strong>矩阵</strong>：就是数字排成的表格。向量是一行，矩阵是好多行。模型里的「参数」就是一个大矩阵。</li>
          <li><strong>相似度</strong>：两个向量有多「像」。意思接近的词，它们的向量方向就接近，相似度就高。</li>
          <li><strong>梯度</strong>：想象你蒙着眼下山，脚往四周探一探，找到最陡的下坡方向，往那边走一步。梯度就是「最陡的下坡方向」，模型靠它知道参数该往哪调。</li>
          <li><strong>损失（Loss）</strong>：模型预测错了多少。Loss 越大，错得越离谱；训练就是想办法让 Loss 越来越小。</li>
        </ul>

        <h3>环境怎么搭</h3>
        <p>在开始之前，你只需要准备一样东西：</p>
        <ol>
          <li><strong>命令提示符（cmd）</strong>：Windows 自带的命令行工具。按 <span class="inline-code">Win + X</span>，选「终端」或「命令提示符」就能打开。项目脚本是原生 <span class="inline-code">.bat</span>，直接运行即可。</li>
        </ol>
        <p>先确认电脑上装了 <span class="inline-code">uv</span>（本项目用它管理 Python 和依赖）。如果没有，按 <span class="inline-code">setup.bat</span> 的提示从 <span class="inline-code">https://astral.sh/uv</span> 安装一次即可。然后进入项目目录，运行：</p>
        <div class="code-block">
          <div class="code-header"><span class="code-lang">cmd</span><button class="copy-btn">复制</button></div>
          <pre><code>cd 你的项目路径（比如 D:\AIProjects\Projects\LLM-Lab）
setup.bat -WithData</code></pre>
        </div>
        <p>脚本会自动完成：定位 uv → 用 uv 安装 Python 3.12 → 同步锁定依赖 → 下载并预处理训练数据 → 运行环境体检和预训练就绪检查。重复运行是安全的。</p>
        <div class="callout callout-warning" style="margin-top:12px">
          <div class="callout-title">不需要额外配置终端策略</div>
          <p style="margin:0">批处理脚本由 <span class="inline-code">cmd</span> 直接执行，不需要修改脚本执行策略。如果提示找不到 <span class="inline-code">uv</span>，按提示安装后重新运行 <span class="inline-code">setup.bat</span>；只想先跳过数据下载，可以去掉 <span class="inline-code">-WithData</span>，正式训练前再运行 <span class="inline-code">uv run LLM-Lab prepare</span>。</p>
        </div>

        <div class="hands-on">
          <div class="hands-on-title">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14.7 6.3a1 1 0 0 0 0 1.4l1.6 1.6a1 1 0 0 0 1.4 0l3.77-3.77a6 6 0 0 1-7.94 7.94l-6.91 6.91a2.12 2.12 0 0 1-3-3l6.91-6.91a6 6 0 0 1 7.94-7.94l-3.76 3.76z"/></svg>
            跑起来看看：环境检测（setup.bat 完成后运行）
          </div>
          <div class="code-block">
            <div class="code-header"><span class="code-lang">cmd</span><button class="copy-btn">复制</button></div>
            <pre><code>uv run LLM-Lab doctor</code></pre>
          </div>
          <p style="margin-bottom:0;font-size:14px;color:var(--text-secondary)">这是项目自带的环境体检命令，会打印 Python/PyTorch 版本、GPU 型号、显存、CUDA 可用性，并附一张 pretrain/sft/dpo 的显存预算表（建议 micro_batch、预估显存、安全状态）。如果显示 CUDA 可用和 GPU 型号，说明环境就绪。如果没检测到 NVIDIA 显卡，会自动用 CPU 兜底（速度慢很多）并打印醒目警告。</p>
          <p style="margin-top:8px;font-size:13px;color:var(--text-muted)"><strong>预期输出（关键部分）：</strong><br>[PASS] hardware.cuda: NVIDIA GeForce RTX xxxx，显存 xx.x GB<br>[PASS] data.pretrain: xxxx 条，seq_len=512<br>[pretrain] micro_batch_size: xx / 预估总显存: xx.x GB ✅ 安全<br>[sft] ...<br>[dpo] ...</p>
          <p style="margin:0;font-size:14px;color:var(--text-secondary)"></p>
        </div>

        <div class="think-box">
          <div class="think-box-title">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" style="width:14px;height:14px"><path d="M9 18h6"/><path d="M10 22h4"/><path d="M15.09 14c.18-.98.65-1.74 1.41-2.5A4.65 4.65 0 0 0 18 8 6 6 0 0 0 6 8c0 1 .23 2.23 1.5 3.5A4.61 4.61 0 0 1 8.91 14"/></svg>
            自己想想看
          </div>
          <ol>
            <li>大模型和搜索引擎有什么区别？为什么大模型能「创造」新内容，搜索引擎只能「找到」已有内容？</li>
            <li>如果模型每次都选概率最高的下一个字，生成的文字会有什么问题？（提示：想想多样性）</li>
          </ol>
        </div>
        <div class="code-ref">对应代码：setup.bat（一键环境部署）、pyproject.toml（项目配置与依赖清单）</div>
              <div class="think-box exercise-box" id="exercises-ch0">
          <div class="think-box-title">练习</div>
          <ol>
            <li>普通程序和机器学习程序的核心区别是什么？大模型属于哪一种？</li>
            <li>为什么说「大模型的本质是预测下一个 token」？这和「理解语言」矛盾吗？</li>
          </ol>
          <details>
            <summary>参考答案</summary>
            <ol>
              <li>普通程序由人把规则写死；机器学习从数据中找规律。大模型是机器学习/深度学习的一种，用海量文本训练。</li>
              <li>生成时每一步都根据前文计算下一个 token 的概率。能稳定预测合理的下一个 token，说明模型压缩了语言规律；这不等同于人类理解，但足以完成很多语言任务。</li>
            </ol>
          </details>
        </div>
