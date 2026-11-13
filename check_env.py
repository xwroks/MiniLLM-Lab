"""兼容入口；新代码请使用 ``MiniLLM-Lab doctor``。"""

from llm_lab.readiness import run_doctor


def main() -> int:
    # guide.md 教学生直接运行本脚本；与 MiniLLM-Lab 命令走同一个输出配置
    # （管道下 UTF-8、终端保持本机编码），否则体检表在管道里是 GBK 乱码
    from core.output import configure_console_output

    configure_console_output()
    return run_doctor()


if __name__ == "__main__":
    raise SystemExit(main())
