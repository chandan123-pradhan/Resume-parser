package service

func GetHealthMessage() map[string]interface{} {
    return map[string]interface{}{
        "service": "Resume Parser API",
        "version": "1.0.0",
        "status":  "running",
    }
}