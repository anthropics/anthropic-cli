feat(apply): manage agents and memory stores on Amazon Bedrock

With `--bedrock-region` in use, `ant apply` creates, updates and archives agents and memory stores on Amazon Bedrock, from the same files as elsewhere. It stops at a skill, an environment, a vault or a deployment, which Amazon Bedrock doesn't have. An agent's `execution_identity` and a memory store's `backend` are sent only on create, and `ant apply` refuses a change to either.
