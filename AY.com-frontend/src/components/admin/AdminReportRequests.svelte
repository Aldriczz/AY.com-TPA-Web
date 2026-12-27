<script lang="ts">
  import { onMount } from "svelte";
  import type { ReportRequest } from "../../lib/interface/interfaces";
  import Alert from "../Alert.svelte";
  import Avatar from "../Avatar.svelte";
  import StateMessage from "../StateMessage.svelte";
  import { userAPI } from "../../lib/api/user";
  import { formatExactTimestamp } from "../../utils/helper";

  let reports: ReportRequest[] = [];
  let isLoading = true;
  let error = "";
  let success = "";

  onMount(async () => {
    await loadReports();
  });

  async function loadReports() {
    try {
      isLoading = true;
      error = "";

      const response = await userAPI.getReportedUsers();
      if(response.success) {
        reports = response.data;
        isLoading = false;
      } else {
        error = response.message;
      }

    } catch (err) {
      error = "An error occurred while loading reports" + err;
    } finally {
      isLoading = false;
    }
  }

  async function handleApprove(report: ReportRequest) {
    try {
      if (!confirm(`Are you sure you want to approve this report? This will ban user ${report.reported_user_details.name}.`)) {
        return;
      }

      error = "";
      success = "";
      const response = await userAPI.acceptReportedUserRequest(report.report_id);
      if(response.success) {
        success = response.message;
        reports = reports.filter(r => r.report_id !== report.report_id);
      } else {
        error = response.message;
      }
    } catch (err) {
      error = "An error occurred while approving the report" + err;
    }
  }

  async function handleReject(report: ReportRequest) {
    try {
      if (!confirm(`Are you sure you want to reject this report against ${report.reported_user_details.name}?`)) {
        return;
      }

      error = "";
      success = "";

      const response = await userAPI.rejectReportedUserRequest(report.report_id);
      if(response.success) {
        success = response.message;
        reports = reports.filter(r => r.report_id !== report.report_id);
      } else {
        error = response.message;
      }
    } catch (err) {
      error = "An error occurred while rejecting the report" + err;
    }
  }
</script>

<h2>Reports</h2>
{#if error && reports?.length}
  <Alert type="error" message={error} />
{/if}
{#if success}
  <Alert type="success" message={success} />
{/if}

{#if isLoading}
  <p class="end" role="status">Loading reports...</p>
{:else if error && !reports?.length}
  <StateMessage error title="Reports could not be loaded" text={error} action="Try again" on:action={loadReports} />
{:else if !reports?.length}
  <StateMessage title="No open reports" text="When somebody reports an account, you decide here." />
{:else}
  <ul class="sheet rows">
    {#each reports as report (report.report_id)}
      <li>
        <span class="person">
          <Avatar src={report.reported_user_details.profile_picture_url} name={report.reported_user_details.name} />
          <span class="person-text">
            <span class="person-name">{report.reported_user_details.name}</span>
            <span class="person-sub">@{report.reported_user_details.username}</span>
          </span>
        </span>
        <span class="reason">
          <strong>{report.reason.replaceAll("_", " ")}</strong>
          <span class="hint">Reported {formatExactTimestamp(report.created_at)}</span>
        </span>
        <div class="actions">
          <button type="button" class="btn small" on:click={() => handleReject(report)}>Dismiss</button>
          <button type="button" class="btn small danger" on:click={() => handleApprove(report)}>Ban account</button>
        </div>
      </li>
    {/each}
  </ul>
{/if}

<style>
  h2 {
    margin-bottom: var(--s3);
    font-size: var(--t-lg);
  }

  .rows {
    padding: var(--s1) 20px;
  }

  .reason {
    display: grid;
    flex: 1 1 200px;
  }

  strong::first-letter {
    text-transform: uppercase;
  }

  strong {
    display: block;
  }
</style>
