<script lang="ts">
  import { onMount } from "svelte";
  import type { ReportRequest } from "../../lib/interface/interfaces";
  import Alert from "../Alert.svelte";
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
        success = response.message;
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

<div class="admin-reports">
  <h2>User Reports</h2>

  {#if error}
    <Alert type="error" message={error} />
  {/if}

  {#if success}
    <Alert type="success" message={success} />
  {/if}

  {#if isLoading}
    <div class="loading">
      <div class="loading-spinner"></div>
      <p>Loading reports...</p>
    </div>
  {:else if !reports}
    <div class="empty-state">
      <p>No user reports found</p>
    </div>
  {:else}
    <div class="reports-list">
      {#each reports as report (report.report_id)}
        <div class="report-card">
          <div class="report-header">
            <div class="report-users">
              <span class="reported">{report.reported_user_details.name} (@{report.reported_user_details.username})</span>
            </div>
          </div>

          <div class="report-details">
            <div class="reason-box">
              <h4>Reason for Report:</h4>
              <p>{report.reason}</p>
            </div>

            <div class="meta-info">
              <div class="info-item">
                <span class="label">Reported on:</span>
                <span class="value">{formatExactTimestamp(report.created_at)}</span>
              </div>
            </div>

          </div>

            <div class="report-actions">
              <button
                type="button"
                class="action-button approve"
                on:click={() => handleApprove(report)}
              >
                Approve (Ban User)
              </button>
              <button
                type="button"
                class="action-button reject"
                on:click={() => handleReject(report)}
              >
                Reject Report
              </button>
            </div>
        </div>
      {/each}
    </div>
  {/if}

</div>

<style>
  .admin-reports {
    width: 100%;
  }

  h2 {
    margin-bottom: 20px;
    color: var(--text-primary);
  }


  .loading {
    display: flex;
    flex-direction: column;
    align-items: center;
    padding: 40px 0;
  }

  .loading-spinner {
    width: 40px;
    height: 40px;
    border: 4px solid rgba(0, 0, 0, 0.1);
    border-left-color: var(--accent-color);
    border-radius: 50%;
    animation: spin 1s linear infinite;
    margin-bottom: 10px;
  }

  @keyframes spin {
    to { transform: rotate(360deg); }
  }

  .empty-state {
    text-align: center;
    padding: 40px;
    color: var(--text-secondary);
    font-style: italic;
    background-color: var(--bg-secondary);
    border-radius: 8px;
  }

  .reports-list {
    display: flex;
    flex-direction: column;
    gap: 20px;
  }

  .report-card {
    background-color: var(--bg-primary);
    border: 1px solid var(--border-color);
    border-radius: 8px;
    padding: 20px;
    transition: transform 0.2s ease, box-shadow 0.2s ease;
  }

  .report-card:hover {
    transform: translateY(-2px);
    box-shadow: 0 4px 8px rgba(0, 0, 0, 0.1);
  }

  .report-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 15px;
    flex-wrap: wrap;
    gap: 10px;
  }

  .report-users {
    font-weight: 500;
  }

  .reported {
    color: #d32f2f;
    font-weight: 600;
  }
  .report-details {
    margin: 15px 0;
  }

  .reason-box {
    background-color: var(--bg-secondary);
    border-radius: 4px;
    padding: 15px;
    margin-bottom: 15px;
  }

  .reason-box h4 {
    margin-top: 0;
    margin-bottom: 8px;
    color: var(--text-primary);
    font-size: 14px;
  }

  .reason-box p {
    margin: 0;
    color: var(--text-primary);
    font-size: 14px;
    line-height: 1.5;
  }

  .meta-info {
    margin-bottom: 15px;
  }

  .info-item {
    font-size: 14px;
  }

  .label {
    color: var(--text-secondary);
    font-weight: 500;
    margin-right: 5px;
  }

  .value {
    color: var(--text-primary);
  }

  .report-actions {
    display: flex;
    gap: 10px;
    margin-top: 15px;
    justify-content: flex-end;
    flex-wrap: wrap;
  }

  .action-button {
    padding: 10px 18px;
    border: none;
    border-radius: 30px;
    font-weight: 600;
    font-size: 14px;
    cursor: pointer;
    transition: all 0.3s ease;
    display: flex;
    align-items: center;
    justify-content: center;
    min-width: 140px;
    box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
  }

  .action-button.approve {
    background-color: var(--accent-color);
    color: white;
  }

  .action-button.approve:hover {
    background-color: #0e8dd6;
    transform: translateY(-2px);
    box-shadow: 0 4px 8px rgba(0, 0, 0, 0.15);
  }

  .action-button.reject {
    background-color: white;
    color: #d32f2f;
    border: 1px solid #d32f2f;
  }

  .action-button.reject:hover {
    background-color: #ffebee;
    transform: translateY(-2px);
    box-shadow: 0 4px 8px rgba(0, 0, 0, 0.15);
  }

  .action-button:active {
    transform: translateY(0);
    box-shadow: 0 1px 2px rgba(0, 0, 0, 0.1);
  }

  @media (max-width: 600px) {
    .report-header {
      flex-direction: column;
      align-items: flex-start;
    }

    .report-actions {
      flex-direction: column;
    }

    .action-button {
      width: 100%;
    }
  }
</style>