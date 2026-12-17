# testdata

- `sample.dcm`：pydicom 生成的 64×64 测试影像（本仓库自造，无版权问题）。

## 不放进仓库的样本

- `.msg`（Outlook 二进制邮件）：第三方样本的授权各不相同，仓库里不存放。
  需要跑 `TestMSGParse` 时，把任意 `.msg` 放到本目录命名 `sample.msg`，
  或设置 `OMNIPEEK_MSG_SAMPLE=<路径>`；没有样本时该测试自动跳过。