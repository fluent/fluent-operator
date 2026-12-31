# Kmsg

The kmsg input plugin reads the Linux kernel log buffer from /dev/kmsg. <br /> /dev/kmsg has to be mounted into the Fluent Bit pods through the FluentBit `volumes` and `volumesMounts`, and reading it usually needs a privileged container (`containerSecurityContext`). <br /> **For full documentation, refer to https://docs.fluentbit.io/manual/pipeline/inputs/kernel-logs**


| Field | Description | Scheme |
| ----- | ----------- | ------ |
| tag | Tag name associated to all records coming from this plugin. | string |
| prioLevel | PrioLevel drops kernel messages with a priority higher than this value (0 emerg to 7 debug). The default of 8 keeps every message. | *int32 |
| threaded | Threaded mechanism allows input plugin to run in a separate thread which helps to desaturate the main pipeline. | *bool |
