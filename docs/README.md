# n8n command reference

Generated from the command help. Do not edit these files by hand:
edit the command's Short, Long, Example or flag usage and run `make docs`.

## n8n API

| Command | Description |
|---|---|
| [`n8n agent create`](n8n_agent_create.md) | Create an Agent |
| [`n8n agent delete`](n8n_agent_delete.md) | Permanently delete an Agent |
| [`n8n agent get`](n8n_agent_get.md) | Get one Agent with its configuration |
| [`n8n agent list`](n8n_agent_list.md) | List Agents |
| [`n8n agent update`](n8n_agent_update.md) | Replace the configuration of an Agent |
| [`n8n agent`](n8n_agent.md) | Manage Agents |
| [`n8n ai-preference create`](n8n_ai-preference_create.md) | Create an AI preference |
| [`n8n ai-preference delete`](n8n_ai-preference_delete.md) | Permanently delete an AI preference |
| [`n8n ai-preference get`](n8n_ai-preference_get.md) | Get one AI preference |
| [`n8n ai-preference list`](n8n_ai-preference_list.md) | List AI preferences |
| [`n8n ai-preference update`](n8n_ai-preference_update.md) | Replace an AI preference |
| [`n8n ai-preference`](n8n_ai-preference.md) | Manage AI preferences |
| [`n8n audit generate`](n8n_audit_generate.md) | Generate a security audit of the instance |
| [`n8n audit`](n8n_audit.md) | Generate security audits of an n8n instance |
| [`n8n community-package install`](n8n_community-package_install.md) | Install a community package |
| [`n8n community-package list`](n8n_community-package_list.md) | List installed community packages |
| [`n8n community-package uninstall`](n8n_community-package_uninstall.md) | Uninstall a community package |
| [`n8n community-package update`](n8n_community-package_update.md) | Update an installed community package |
| [`n8n community-package`](n8n_community-package.md) | Manage community node packages |
| [`n8n credential create`](n8n_credential_create.md) | Create a credential from secret JSON |
| [`n8n credential delete`](n8n_credential_delete.md) | Permanently delete a credential |
| [`n8n credential dependencies`](n8n_credential_dependencies.md) | List the workflows and agents that use a credential |
| [`n8n credential get`](n8n_credential_get.md) | Get credential metadata |
| [`n8n credential list`](n8n_credential_list.md) | List credential metadata |
| [`n8n credential schema`](n8n_credential_schema.md) | Show credential data JSON Schema |
| [`n8n credential test`](n8n_credential_test.md) | Test stored credential data |
| [`n8n credential transfer`](n8n_credential_transfer.md) | Transfer a credential to another project |
| [`n8n credential update`](n8n_credential_update.md) | Update a credential from secret JSON |
| [`n8n credential-policy attachment get`](n8n_credential-policy_attachment_get.md) | Get credential type policy attachments |
| [`n8n credential-policy attachment set`](n8n_credential-policy_attachment_set.md) | Replace credential type policy attachments |
| [`n8n credential-policy attachment`](n8n_credential-policy_attachment.md) | Manage attached credential type policy documents |
| [`n8n credential-policy document create`](n8n_credential-policy_document_create.md) | Create credential type policy documents |
| [`n8n credential-policy document delete`](n8n_credential-policy_document_delete.md) | Delete credential type policy documents |
| [`n8n credential-policy document get`](n8n_credential-policy_document_get.md) | Get credential type policy documents |
| [`n8n credential-policy document list`](n8n_credential-policy_document_list.md) | List credential type policy documents |
| [`n8n credential-policy document set`](n8n_credential-policy_document_set.md) | Replace credential type policy documents |
| [`n8n credential-policy document`](n8n_credential-policy_document.md) | Manage reusable credential type policy documents |
| [`n8n credential-policy instance get`](n8n_credential-policy_instance_get.md) | Get the instance credential type policy |
| [`n8n credential-policy instance set`](n8n_credential-policy_instance_set.md) | Replace the instance credential type policy |
| [`n8n credential-policy instance`](n8n_credential-policy_instance.md) | Manage instance credential type policies |
| [`n8n credential-policy project get`](n8n_credential-policy_project_get.md) | Get the project credential type policy |
| [`n8n credential-policy project set`](n8n_credential-policy_project_set.md) | Replace the project credential type policy |
| [`n8n credential-policy project`](n8n_credential-policy_project.md) | Manage project credential type policies |
| [`n8n credential-policy`](n8n_credential-policy.md) | Manage credential type availability policies |
| [`n8n credential`](n8n_credential.md) | Manage node credentials without exposing secrets |
| [`n8n data-table column create`](n8n_data-table_column_create.md) | Add a column to a data table |
| [`n8n data-table column delete`](n8n_data-table_column_delete.md) | Permanently delete a column and its data |
| [`n8n data-table column list`](n8n_data-table_column_list.md) | List the columns of a data table |
| [`n8n data-table column update`](n8n_data-table_column_update.md) | Rename or reorder a column |
| [`n8n data-table column`](n8n_data-table_column.md) | Manage the columns of a data table |
| [`n8n data-table create`](n8n_data-table_create.md) | Create a data table |
| [`n8n data-table delete`](n8n_data-table_delete.md) | Permanently delete a data table and every row in it |
| [`n8n data-table dependencies`](n8n_data-table_dependencies.md) | List the workflows that use a data table |
| [`n8n data-table get`](n8n_data-table_get.md) | Show one data table and its columns |
| [`n8n data-table list`](n8n_data-table_list.md) | List data tables |
| [`n8n data-table row clear`](n8n_data-table_row_clear.md) | Permanently delete every row of a data table |
| [`n8n data-table row delete`](n8n_data-table_row_delete.md) | Permanently delete the rows matching a filter |
| [`n8n data-table row insert`](n8n_data-table_row_insert.md) | Insert rows into a data table |
| [`n8n data-table row list`](n8n_data-table_row_list.md) | List the rows of a data table |
| [`n8n data-table row update`](n8n_data-table_row_update.md) | Update every row matching a filter |
| [`n8n data-table row upsert`](n8n_data-table_row_upsert.md) | Update the row matching a filter, or insert it |
| [`n8n data-table row`](n8n_data-table_row.md) | Read and change the rows of a data table |
| [`n8n data-table update`](n8n_data-table_update.md) | Rename a data table |
| [`n8n data-table`](n8n_data-table.md) | Manage data tables, their rows and their columns |
| [`n8n discover`](n8n_discover.md) | List the API capabilities available to the current credential |
| [`n8n evaluation cancel`](n8n_evaluation_cancel.md) | Cancel a new or running evaluation |
| [`n8n evaluation case list`](n8n_evaluation_case_list.md) | List per-case results for an evaluation run |
| [`n8n evaluation case`](n8n_evaluation_case.md) | Inspect cases within an evaluation run |
| [`n8n evaluation create`](n8n_evaluation_create.md) | Start an asynchronous workflow evaluation |
| [`n8n evaluation get`](n8n_evaluation_get.md) | Show one evaluation run and its aggregate result |
| [`n8n evaluation list`](n8n_evaluation_list.md) | List evaluation runs for a workflow |
| [`n8n evaluation`](n8n_evaluation.md) | Run and inspect workflow evaluations |
| [`n8n execution delete`](n8n_execution_delete.md) | Permanently delete one stored execution |
| [`n8n execution get`](n8n_execution_get.md) | Show one execution |
| [`n8n execution list`](n8n_execution_list.md) | List executions with status, workflow and time filters |
| [`n8n execution retry`](n8n_execution_retry.md) | Retry a failed execution as a new run |
| [`n8n execution stop-many`](n8n_execution_stop-many.md) | Stop active executions matching filters |
| [`n8n execution stop`](n8n_execution_stop.md) | Stop one queued, running, or waiting execution |
| [`n8n execution tag list`](n8n_execution_tag_list.md) | List annotation tags on one execution |
| [`n8n execution tag set`](n8n_execution_tag_set.md) | Replace annotation tags on one execution |
| [`n8n execution tag`](n8n_execution_tag.md) | Read and replace annotation tags on an execution |
| [`n8n execution`](n8n_execution.md) | Inspect, stop, retry and delete workflow executions |
| [`n8n folder create`](n8n_folder_create.md) | Create a folder in a project |
| [`n8n folder delete`](n8n_folder_delete.md) | Delete a folder and move or archive what it holds |
| [`n8n folder get`](n8n_folder_get.md) | Show one folder with its totals |
| [`n8n folder list`](n8n_folder_list.md) | List the folders of a project |
| [`n8n folder update`](n8n_folder_update.md) | Rename a folder or move it under another folder |
| [`n8n folder`](n8n_folder.md) | Manage the folders of a project |
| [`n8n git-connection clone`](n8n_git-connection_clone.md) | Clone the Git repository locally |
| [`n8n git-connection create`](n8n_git-connection_create.md) | Create the Git connection |
| [`n8n git-connection delete`](n8n_git-connection_delete.md) | Permanently delete a Git connection |
| [`n8n git-connection disconnect`](n8n_git-connection_disconnect.md) | Remove the local Git checkout |
| [`n8n git-connection get`](n8n_git-connection_get.md) | Show one Git connection |
| [`n8n git-connection list`](n8n_git-connection_list.md) | List Git connections |
| [`n8n git-connection project add`](n8n_git-connection_project_add.md) | Add a project to a Git connection |
| [`n8n git-connection project list`](n8n_git-connection_project_list.md) | List projects linked to a Git connection |
| [`n8n git-connection project remove`](n8n_git-connection_project_remove.md) | Remove a project from a Git connection |
| [`n8n git-connection project`](n8n_git-connection_project.md) | Manage projects linked to a Git connection |
| [`n8n git-connection pull`](n8n_git-connection_pull.md) | Pull the Git remote into this instance |
| [`n8n git-connection push`](n8n_git-connection_push.md) | Push all team projects to the Git remote |
| [`n8n git-connection update`](n8n_git-connection_update.md) | Update a Git connection |
| [`n8n git-connection`](n8n_git-connection.md) | Manage the Git connection, its projects, and push/pull sync |
| [`n8n insight summary`](n8n_insight_summary.md) | Show aggregate execution insights |
| [`n8n insight`](n8n_insight.md) | Read aggregate execution insights |
| [`n8n ldap get`](n8n_ldap_get.md) | Get LDAP configuration |
| [`n8n ldap set`](n8n_ldap_set.md) | Fully replace LDAP configuration |
| [`n8n ldap sync history`](n8n_ldap_sync_history.md) | List LDAP synchronization history |
| [`n8n ldap sync run`](n8n_ldap_sync_run.md) | Run LDAP synchronization |
| [`n8n ldap sync`](n8n_ldap_sync.md) | Inspect or run LDAP synchronization |
| [`n8n ldap`](n8n_ldap.md) | Manage licensed LDAP settings and synchronization |
| [`n8n log-stream destination create`](n8n_log-stream_destination_create.md) | Create a log streaming destination |
| [`n8n log-stream destination delete`](n8n_log-stream_destination_delete.md) | Delete a log streaming destination |
| [`n8n log-stream destination get`](n8n_log-stream_destination_get.md) | Get a log streaming destination |
| [`n8n log-stream destination list`](n8n_log-stream_destination_list.md) | List configured log streaming destinations |
| [`n8n log-stream destination test`](n8n_log-stream_destination_test.md) | Send one test message to a destination |
| [`n8n log-stream destination update`](n8n_log-stream_destination_update.md) | Fully replace a log streaming destination |
| [`n8n log-stream destination`](n8n_log-stream_destination.md) | Create, inspect, replace, test, or delete destinations |
| [`n8n log-stream event-type list`](n8n_log-stream_event-type_list.md) | List event names available for streaming |
| [`n8n log-stream event-type`](n8n_log-stream_event-type.md) | Inspect streamable event types |
| [`n8n log-stream`](n8n_log-stream.md) | Manage licensed log streaming destinations |
| [`n8n node-policy attachment get`](n8n_node-policy_attachment_get.md) | Get node type policy attachments |
| [`n8n node-policy attachment set`](n8n_node-policy_attachment_set.md) | Replace node type policy attachments |
| [`n8n node-policy attachment`](n8n_node-policy_attachment.md) | Manage attached node type policy documents |
| [`n8n node-policy document create`](n8n_node-policy_document_create.md) | Create node type policy documents |
| [`n8n node-policy document delete`](n8n_node-policy_document_delete.md) | Delete node type policy documents |
| [`n8n node-policy document get`](n8n_node-policy_document_get.md) | Get node type policy documents |
| [`n8n node-policy document list`](n8n_node-policy_document_list.md) | List node type policy documents |
| [`n8n node-policy document set`](n8n_node-policy_document_set.md) | Replace node type policy documents |
| [`n8n node-policy document`](n8n_node-policy_document.md) | Manage reusable node type policy documents |
| [`n8n node-policy instance get`](n8n_node-policy_instance_get.md) | Get the instance node type policy |
| [`n8n node-policy instance set`](n8n_node-policy_instance_set.md) | Fully replace the instance node type policy |
| [`n8n node-policy instance`](n8n_node-policy_instance.md) | Manage the instance node type policy |
| [`n8n node-policy project get`](n8n_node-policy_project_get.md) | Get a project's node type policy |
| [`n8n node-policy project set`](n8n_node-policy_project_set.md) | Fully replace a project's node type policy |
| [`n8n node-policy project`](n8n_node-policy_project.md) | Manage a project's node type policy |
| [`n8n node-policy`](n8n_node-policy.md) | Manage node type availability policies |
| [`n8n oidc get`](n8n_oidc_get.md) | Get OIDC SSO configuration |
| [`n8n oidc set`](n8n_oidc_set.md) | Fully replace OIDC SSO configuration |
| [`n8n oidc`](n8n_oidc.md) | Manage licensed OIDC SSO settings |
| [`n8n otel get`](n8n_otel_get.md) | Get effective OpenTelemetry settings |
| [`n8n otel set`](n8n_otel_set.md) | Fully replace OpenTelemetry settings |
| [`n8n otel test-trace`](n8n_otel_test-trace.md) | Send one test span to an OTLP collector |
| [`n8n otel`](n8n_otel.md) | Manage OpenTelemetry tracing settings |
| [`n8n package export`](n8n_package_export.md) | Export agents, workflows, folders, or projects as an n8n package (beta) |
| [`n8n package import-selection`](n8n_package_import-selection.md) | Import chosen workflows from one project of an n8n package (beta) |
| [`n8n package import`](n8n_package_import.md) | Import an n8n package into a project (beta) |
| [`n8n package`](n8n_package.md) | Export and import n8n packages (beta) |
| [`n8n project create`](n8n_project_create.md) | Create a project |
| [`n8n project delete`](n8n_project_delete.md) | Permanently delete a project |
| [`n8n project list`](n8n_project_list.md) | List projects |
| [`n8n project update`](n8n_project_update.md) | Rename a project |
| [`n8n project user add`](n8n_project_user_add.md) | Add one or more users to a project |
| [`n8n project user list`](n8n_project_user_list.md) | List the members of a project |
| [`n8n project user remove`](n8n_project_user_remove.md) | Remove a member from a project |
| [`n8n project user role set`](n8n_project_user_role_set.md) | Set a member's project role |
| [`n8n project user role`](n8n_project_user_role.md) | Manage members' project roles |
| [`n8n project user`](n8n_project_user.md) | Manage project members |
| [`n8n project`](n8n_project.md) | Manage projects and their members |
| [`n8n promotion apply-continue`](n8n_promotion_apply-continue.md) | Continue a reviewed connection apply after binding setup |
| [`n8n promotion apply`](n8n_promotion_apply.md) | Apply the Git remote into this instance |
| [`n8n promotion checkout clone`](n8n_promotion_checkout_clone.md) | Clone one promotion checkout locally |
| [`n8n promotion checkout disconnect`](n8n_promotion_checkout_disconnect.md) | Remove one promotion checkout |
| [`n8n promotion checkout`](n8n_promotion_checkout.md) | Manage promotion checkouts |
| [`n8n promotion config apply set`](n8n_promotion_config_apply_set.md) | Replace the apply direction config |
| [`n8n promotion config apply`](n8n_promotion_config_apply.md) | Manage the apply direction config |
| [`n8n promotion config delete`](n8n_promotion_config_delete.md) | Delete one direction config |
| [`n8n promotion config promote set`](n8n_promotion_config_promote_set.md) | Replace the promote direction config |
| [`n8n promotion config promote`](n8n_promotion_config_promote.md) | Manage the promote direction config |
| [`n8n promotion config`](n8n_promotion_config.md) | Manage promotion direction configs |
| [`n8n promotion connection create`](n8n_promotion_connection_create.md) | Create a promotion connection |
| [`n8n promotion connection delete`](n8n_promotion_connection_delete.md) | Permanently delete a promotion connection |
| [`n8n promotion connection get`](n8n_promotion_connection_get.md) | Show one promotion connection |
| [`n8n promotion connection list`](n8n_promotion_connection_list.md) | List promotion connections |
| [`n8n promotion connection update`](n8n_promotion_connection_update.md) | Update a promotion connection |
| [`n8n promotion connection`](n8n_promotion_connection.md) | Manage promotion connections |
| [`n8n promotion environment apply-continue`](n8n_promotion_environment_apply-continue.md) | Continue a reviewed environment apply after binding setup |
| [`n8n promotion environment apply`](n8n_promotion_environment_apply.md) | Apply an environment's Git branch into this instance |
| [`n8n promotion environment change-details`](n8n_promotion_environment_change-details.md) | Read the content of changed resources in a whole-instance apply preview |
| [`n8n promotion environment changes`](n8n_promotion_environment_changes.md) | Preview a whole-instance apply (n8n 2.50 and later) |
| [`n8n promotion environment connect`](n8n_promotion_environment_connect.md) | Prepare the local checkout of a promotion environment |
| [`n8n promotion environment create`](n8n_promotion_environment_create.md) | Create a promotion environment |
| [`n8n promotion environment delete`](n8n_promotion_environment_delete.md) | Permanently delete a promotion environment |
| [`n8n promotion environment disconnect`](n8n_promotion_environment_disconnect.md) | Remove the local checkout of a promotion environment |
| [`n8n promotion environment get`](n8n_promotion_environment_get.md) | Show one promotion environment |
| [`n8n promotion environment list`](n8n_promotion_environment_list.md) | List promotion environments |
| [`n8n promotion environment missing-projects`](n8n_promotion_environment_missing-projects.md) | List branch projects missing on this instance (n8n 2.47 and later) |
| [`n8n promotion environment project add`](n8n_promotion_environment_project_add.md) | Link a project to a promotion environment |
| [`n8n promotion environment project list`](n8n_promotion_environment_project_list.md) | List projects linked to a promotion environment |
| [`n8n promotion environment project remove`](n8n_promotion_environment_project_remove.md) | Unlink a project from a promotion environment |
| [`n8n promotion environment project`](n8n_promotion_environment_project.md) | Manage projects linked to a promotion environment |
| [`n8n promotion environment promote`](n8n_promotion_environment_promote.md) | Promote team projects to an environment's Git remote |
| [`n8n promotion environment update`](n8n_promotion_environment_update.md) | Update a promotion environment |
| [`n8n promotion environment`](n8n_promotion_environment.md) | Manage promotion environments (n8n 2.46 and later) |
| [`n8n promotion project add`](n8n_promotion_project_add.md) | Add a project to a promotion connection |
| [`n8n promotion project apply-continue`](n8n_promotion_project_apply-continue.md) | Continue a reviewed project apply after binding setup |
| [`n8n promotion project apply`](n8n_promotion_project_apply.md) | Apply selected workflow and folder changes from a project's branch |
| [`n8n promotion project change-details`](n8n_promotion_project_change-details.md) | Read the content of changed resources in a project preview |
| [`n8n promotion project changes`](n8n_promotion_project_changes.md) | Preview the changes of a project's promotion branch |
| [`n8n promotion project list`](n8n_promotion_project_list.md) | List projects linked to a promotion connection |
| [`n8n promotion project promote`](n8n_promotion_project_promote.md) | Promote selected project workflows and folders to the remote branch |
| [`n8n promotion project remove`](n8n_promotion_project_remove.md) | Remove a project from a promotion connection |
| [`n8n promotion project`](n8n_promotion_project.md) | Manage projects linked to a promotion connection |
| [`n8n promotion promote`](n8n_promotion_promote.md) | Promote team projects to the Git remote |
| [`n8n promotion provider branches`](n8n_promotion_provider_branches.md) | List branches of a GitLab repository |
| [`n8n promotion provider create`](n8n_promotion_provider_create.md) | Create a promotion provider |
| [`n8n promotion provider delete`](n8n_promotion_provider_delete.md) | Permanently delete a promotion provider |
| [`n8n promotion provider get`](n8n_promotion_provider_get.md) | Show one promotion provider |
| [`n8n promotion provider list`](n8n_promotion_provider_list.md) | List promotion providers |
| [`n8n promotion provider repositories`](n8n_promotion_provider_repositories.md) | List repositories available to a GitLab provider |
| [`n8n promotion provider update`](n8n_promotion_provider_update.md) | Update a promotion provider |
| [`n8n promotion provider`](n8n_promotion_provider.md) | Manage promotion providers |
| [`n8n promotion`](n8n_promotion.md) | Manage promotion providers, environments, connections, and apply/promote sync |
| [`n8n rate-limit get`](n8n_rate-limit_get.md) | Get Public API rate-limit settings |
| [`n8n rate-limit set`](n8n_rate-limit_set.md) | Fully replace Public API rate-limit settings |
| [`n8n rate-limit`](n8n_rate-limit.md) | Manage Public API rate limits |
| [`n8n role create`](n8n_role_create.md) | Create a custom role |
| [`n8n role delete`](n8n_role_delete.md) | Permanently delete a custom role |
| [`n8n role get`](n8n_role_get.md) | Get one role |
| [`n8n role list`](n8n_role_list.md) | List global and project roles |
| [`n8n role update`](n8n_role_update.md) | Fully replace a custom role |
| [`n8n role-mapping create`](n8n_role-mapping_create.md) | Create a role-mapping rule |
| [`n8n role-mapping delete`](n8n_role-mapping_delete.md) | Permanently delete a role-mapping rule |
| [`n8n role-mapping list`](n8n_role-mapping_list.md) | List role-mapping rules |
| [`n8n role-mapping move`](n8n_role-mapping_move.md) | Move a rule in its evaluation order |
| [`n8n role-mapping update`](n8n_role-mapping_update.md) | Update a role-mapping rule |
| [`n8n role-mapping`](n8n_role-mapping.md) | Manage identity-provider role-mapping rules |
| [`n8n role`](n8n_role.md) | Manage global and project roles |
| [`n8n saml get`](n8n_saml_get.md) | Get SAML SSO configuration |
| [`n8n saml set`](n8n_saml_set.md) | Fully replace SAML SSO configuration |
| [`n8n saml`](n8n_saml.md) | Manage licensed SAML SSO settings |
| [`n8n security-policy get`](n8n_security-policy_get.md) | Get effective security policy |
| [`n8n security-policy set`](n8n_security-policy_set.md) | Fully replace security policy |
| [`n8n security-policy`](n8n_security-policy.md) | Manage instance security policy |
| [`n8n source-control pull`](n8n_source-control_pull.md) | Pull remote Git changes into this instance |
| [`n8n source-control push`](n8n_source-control_push.md) | Commit and push local changes to the Git remote |
| [`n8n source-control status`](n8n_source-control_status.md) | Preview pending source-control changes |
| [`n8n source-control`](n8n_source-control.md) | Preview, push, and pull source-controlled instance changes |
| [`n8n tag create`](n8n_tag_create.md) | Create a tag |
| [`n8n tag delete`](n8n_tag_delete.md) | Permanently delete a tag |
| [`n8n tag get`](n8n_tag_get.md) | Get one tag |
| [`n8n tag list`](n8n_tag_list.md) | List tags |
| [`n8n tag update`](n8n_tag_update.md) | Rename a tag |
| [`n8n tag`](n8n_tag.md) | Manage workflow tags |
| [`n8n user create`](n8n_user_create.md) | Invite one or more users |
| [`n8n user delete`](n8n_user_delete.md) | Permanently delete a user |
| [`n8n user get`](n8n_user_get.md) | Get one user by ID or email |
| [`n8n user list`](n8n_user_list.md) | List instance or project users |
| [`n8n user role set`](n8n_user_role_set.md) | Set a user's global role |
| [`n8n user role`](n8n_user_role.md) | Manage users' global roles |
| [`n8n user`](n8n_user.md) | Manage instance users and global roles |
| [`n8n variable create`](n8n_variable_create.md) | Create a variable |
| [`n8n variable delete`](n8n_variable_delete.md) | Permanently delete a variable |
| [`n8n variable list`](n8n_variable_list.md) | List variables and their values |
| [`n8n variable update`](n8n_variable_update.md) | Fully replace a variable |
| [`n8n variable`](n8n_variable.md) | Manage instance and project variables |
| [`n8n workflow archive`](n8n_workflow_archive.md) | Archive a workflow, the reversible soft delete |
| [`n8n workflow create`](n8n_workflow_create.md) | Create a workflow from a definition or as an empty one |
| [`n8n workflow delete`](n8n_workflow_delete.md) | Permanently delete a workflow |
| [`n8n workflow dependencies`](n8n_workflow_dependencies.md) | List what a workflow uses and what uses it |
| [`n8n workflow get`](n8n_workflow_get.md) | Show one workflow with its definition |
| [`n8n workflow history`](n8n_workflow_history.md) | List the saved versions of a workflow |
| [`n8n workflow list`](n8n_workflow_list.md) | List workflows |
| [`n8n workflow publish`](n8n_workflow_publish.md) | Publish a workflow so its triggers run |
| [`n8n workflow run`](n8n_workflow_run.md) | Run a workflow up to a node, reusing earlier run data |
| [`n8n workflow tag list`](n8n_workflow_tag_list.md) | List the tags attached to a workflow |
| [`n8n workflow tag set`](n8n_workflow_tag_set.md) | Replace the tags of a workflow |
| [`n8n workflow tag`](n8n_workflow_tag.md) | Read and replace the tags of a workflow |
| [`n8n workflow transfer`](n8n_workflow_transfer.md) | Move a workflow to another project |
| [`n8n workflow unarchive`](n8n_workflow_unarchive.md) | Restore an archived workflow |
| [`n8n workflow unpublish`](n8n_workflow_unpublish.md) | Take the published version of a workflow offline |
| [`n8n workflow update`](n8n_workflow_update.md) | Replace the definition of a workflow |
| [`n8n workflow version get`](n8n_workflow_version_get.md) | Show one stored version of a workflow |
| [`n8n workflow version`](n8n_workflow_version.md) | Read a stored version of a workflow |
| [`n8n workflow`](n8n_workflow.md) | Manage workflows, their versions and their tags |

## CLI-only extensions

CLI setup and beyond-spec helpers, maintained here. No equivalent n8n endpoint.

| Command | Description |
|---|---|
| [`n8n auth login`](n8n_auth_login.md) | Store a credential for an n8n instance |
| [`n8n auth logout`](n8n_auth_logout.md) | Delete the stored credential for a context |
| [`n8n auth status`](n8n_auth_status.md) | Show the active context, instance and credential state |
| [`n8n auth`](n8n_auth.md) | Log in to an n8n instance and inspect stored credentials |
| [`n8n completion`](n8n_completion.md) | Generate a shell completion script |
| [`n8n config context delete`](n8n_config_context_delete.md) | Delete a context and its stored credential |
| [`n8n config context list`](n8n_config_context_list.md) | List saved contexts |
| [`n8n config context rename`](n8n_config_context_rename.md) | Rename a saved context without changing its credentials |
| [`n8n config context use`](n8n_config_context_use.md) | Select the context used by subsequent commands |
| [`n8n config context`](n8n_config_context.md) | Manage saved instance contexts |
| [`n8n config`](n8n_config.md) | Inspect and edit stored CLI configuration |
| [`n8n execution trace`](n8n_execution_trace.md) | Show one execution node by node, optionally as it runs |
| [`n8n execution watch`](n8n_execution_watch.md) | Show executions live as they start and finish |
| [`n8n update`](n8n_update.md) | Update this CLI to the latest release |
| [`n8n version`](n8n_version.md) | Print build information |
| [`n8n workflow copy`](n8n_workflow_copy.md) | Copy a saved workflow definition from one context to another |
| [`n8n workflow diff`](n8n_workflow_diff.md) | Compare saved workflows across two contexts |
| [`n8n`](n8n.md) | Command-line client for the n8n API |
