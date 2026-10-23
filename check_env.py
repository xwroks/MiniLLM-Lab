"""兼容入口；新代码请使用 ``LLM-Lab doctor``。"""
from llm_lab.readiness import run_doctor

def main() -> int:
    return run_doctor()

if __name__ == "__main__":
    raise SystemExit(main())
