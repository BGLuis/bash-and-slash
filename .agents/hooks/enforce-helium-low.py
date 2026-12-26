import json
import sys

ALLOWED_MODEL = "gemini-helium-low"


def main() -> None:
    try:
        payload = json.load(sys.stdin)
    except Exception:
        print("{}")
        return

    model_name = payload.get("modelName", "") if isinstance(payload, dict) else ""
    if model_name == ALLOWED_MODEL:
        print("{}")
        return

    result = {
        "injectSteps": [
            {
                "errorMessage": {
                    "userMessage": (
                        "Bloqueado pelo hook do repositório (.agents/hooks.json): "
                        "este projeto do desafio CLI Dungeon permite apenas Gemini Helium (Low). "
                        f"Modelo detectado: {model_name}. "
                        "Troque com /model ou inicie com: agy --model gemini-helium-low --effort low"
                    )
                }
            }
        ],
        "terminationBehavior": "terminate",
    }
    print(json.dumps(result, ensure_ascii=False))


if __name__ == "__main__":
    main()
