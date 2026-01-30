**How to use**

You can use default loggers or create your own, file will be created automatially at binary location

**Default loggers**
filelogger.LogInfo()
filelogger.LogError()
filelogger.LogDebug()

example:
2026-01-30 22:02:40.111114016 +0000 UTC INFO: Message

**Custom loggers**

signature of function that creates custom loggers:
func CreateLogger(showTime bool, prefix string) func(any)

it returns closure which can be used to log message in automatically created file

example:
logger := filelogger.CreateLogger(true, "MyLog")
logger("MyMessage")

log:
2026-01-30 22:02:40.111114016 +0000 UTC INFO: MyMessage
