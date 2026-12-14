The plugin needs to be authenticated with your Azure account in order to fetch information about your cloud setup.

You can either authenticate with `az login` (when running locally), or by using a "service principal" and exporting environment variables (appropriate for automated deployments).

You can find out more about authentication with Azure at Azure's [documentation](https://github.com/Azure/azure-sdk-for-go) for the Go SDK.

For a sovereign cloud such as Azure Government or Azure China, also set the `AZURE_AUTHORITY_HOST` environment variable to that cloud's Microsoft Entra authority host (for example `https://login.microsoftonline.us`), and set `endpoint` in the spec.
