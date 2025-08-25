<script lang="ts">
    import type { User } from "../../lib/interface/interfaces";
    import Card from "../Card.svelte";
    import Input from "../Input.svelte";
    import Button from "../Button.svelte";
    import Alert from "../Alert.svelte";
    import VerifiedBadge from "../VerifiedBadge.svelte";
    import { userAPI } from "../../lib/api/user";

    export let user: User;

    let identityCardNumber: string = "";
    let reason: string = "";
    let facePicture: File | null = null;
    let submitting: boolean = false;
    let formError: string = "";
    let formSuccess: string = "";

    const isPremiumUser: boolean = user?.is_verified || false;

    function handleFacePictureChange(event: Event) {
        const target = event.target as HTMLInputElement;
        if (target.files && target.files[0]) {
            const file = target.files[0];
            if (!file.type.startsWith("image/")) {
                formError = "Only image files are allowed for the face picture.";
                facePicture = null;
                return;
            }
            facePicture = file;
        }
    }

    async function handlePremiumRequest(event: Event) {
        event.preventDefault();
        formError = "";
        formSuccess = "";

        if (!identityCardNumber || !reason || !facePicture) {
            formError = "Please fill in all required fields.";
            return;
        }

        submitting = true;

        try {
            const formData = new FormData();
            formData.append("userId", user.user_id);
            formData.append("identityCardNumber", identityCardNumber);
            formData.append("reason", reason);
            formData.append("facePicture", facePicture);

            const response = await userAPI.createPremiumRequest(formData);

            if (response.success) {
                formSuccess = "Premium verification request submitted successfully!";
                identityCardNumber = "";
                reason = "";
                facePicture = null;
                const fileInput = document.getElementById("face-picture") as HTMLInputElement;
                if (fileInput) fileInput.value = "";
            } else {
                formError = response.message || "Failed to submit premium verification request.";
            }
        } catch (err) {
            formError = "An error occurred while submitting your premium verification request." + err;
        } finally {
            submitting = false;
        }
    }
</script>

<main class="premium-container">
    <div class="premium-header">
        <h1>Premium Verification</h1>
        <p class="description">
            Get verified and receive a blue checkmark
            <VerifiedBadge size="medium" />
            next to your name for increased recognition.
        </p>
    </div>

    <div class="card-container">
        <Card title="Benefits of Premium Verification" size="large" elevation="medium">
            <div class="benefits">
                <div class="benefit-item">
                    <div class="benefit-icon">✓</div>
                    <div class="benefit-text">
                        <h3>Blue Verification Badge</h3>
                        <p>Stand out with a blue checkmark next to your name</p>
                    </div>
                </div>

                <div class="benefit-item">
                    <div class="benefit-icon">✓</div>
                    <div class="benefit-text">
                        <h3>Increased Credibility</h3>
                        <p>Gain more trust within the community</p>
                    </div>
                </div>

                <div class="benefit-item">
                    <div class="benefit-icon">✓</div>
                    <div class="benefit-text">
                        <h3>Better Visibility</h3>
                        <p>Enhanced visibility in search results</p>
                    </div>
                </div>
            </div>
        </Card>
    </div>

    {#if isPremiumUser}
        <div class="verification-status verified">
            <div class="status-icon">✓</div>
            <div class="status-text">
                <h2>You are already verified!</h2>
                <p>Your account has been verified with a blue checkmark <VerifiedBadge size="small" /></p>
            </div>
        </div>
    {:else}
        <div class="verification-form-container">
            <h2>Apply for Premium Verification</h2>

            {#if formError}
                <Alert type="error" message={formError} />
            {/if}

            {#if formSuccess}
                <Alert type="success" message={formSuccess} />
            {/if}

            <form on:submit={handlePremiumRequest} class="verification-form">
                <div class="form-group">
                    <label for="identity-card">National Identity Card Number <span class="required">*</span></label>
                    <Input
                        id="identity-card"
                        type="text"
                        name="identityCard"
                        placeholder="Enter your National Identity Card Number"
                        bind:value={identityCardNumber}
                        required
                    />
                    <small class="secure-info">This information is encrypted and stored securely.</small>
                </div>

                <div class="form-group">
                    <label for="reason">Reason for Verification <span class="required">*</span></label>
                    <textarea
                        id="reason"
                        placeholder="Why would you like to be verified?"
                        bind:value={reason}
                        rows="3"
                        required
                    ></textarea>
                </div>

                <div class="form-group">
                    <label for="face-picture">Your Face Picture <span class="required">*</span></label>
                    <div class="file-input-container">
                        <input
                            id="face-picture"
                            type="file"
                            accept="image/*"
                            on:change={handleFacePictureChange}
                            class="file-input"
                            required
                        />
                        <label for="face-picture" class="file-label">
                            {facePicture ? facePicture.name : "Choose file"}
                        </label>
                    </div>
                    {#if facePicture}
                        <div class="file-preview">
                            <img src={URL.createObjectURL(facePicture)} alt="Face picture preview" />
                        </div>
                    {/if}
                    <small>Please upload a clear photo of your face for verification purposes.</small>
                </div>

                <div class="form-actions">
                    <Button
                        type="submit"
                        disabled={submitting}
                        variant="primary"
                        size="large"
                    >
                        {submitting ? "Submitting..." : "Submit Verification Request"}
                    </Button>
                </div>
            </form>

            <div class="verification-info">
                <h3>What happens next?</h3>
                <p>
                    Once you submit your verification request, our admin team will review your information.
                </p>
            </div>
        </div>
    {/if}
</main>

<style>
    .premium-container {
        max-width: 800px;
        margin: 0 auto;
        padding: 20px;
        color: var(--text-primary);
    }

    .premium-header {
        text-align: center;
        margin-bottom: 32px;
        padding-bottom: 20px;
        border-bottom: 1px solid var(--border-color);
    }

    .premium-header h1 {
        font-size: 28px;
        font-weight: 800;
        margin-bottom: 10px;
        color: var(--text-primary);
    }

    .description {
        font-size: 16px;
        color: var(--text-secondary);
        display: flex;
        align-items: center;
        justify-content: center;
        gap: 4px;
    }

    .card-container {
        margin-bottom: 32px;
    }

    .benefits {
        padding: 16px 0;
    }

    .benefit-item {
        display: flex;
        align-items: flex-start;
        margin-bottom: 20px;
    }

    .benefit-icon {
        background-color: var(--accent-color);
        color: white;
        width: 28px;
        height: 28px;
        border-radius: 50%;
        display: flex;
        align-items: center;
        justify-content: center;
        font-weight: bold;
        margin-right: 16px;
        flex-shrink: 0;
    }

    .benefit-text h3 {
        margin: 0 0 5px 0;
        font-size: 18px;
        font-weight: 600;
    }

    .benefit-text p {
        margin: 0;
        color: var(--text-secondary);
        font-size: 14px;
    }

    .verification-status {
        background-color: var(--bg-primary);
        border: 1px solid var(--border-color);
        border-radius: 12px;
        padding: 24px;
        display: flex;
        align-items: center;
        margin-bottom: 32px;
    }

    .verification-status.verified {
        background-color: #e8f5e9;
        border-color: #c8e6c9;
    }

    .status-icon {
        width: 48px;
        height: 48px;
        background-color: #2e7d32;
        color: white;
        border-radius: 50%;
        display: flex;
        align-items: center;
        justify-content: center;
        font-size: 24px;
        margin-right: 20px;
    }

    .status-text h2 {
        margin: 0 0 5px 0;
        font-size: 20px;
        color: #2e7d32;
    }

    .status-text p {
        margin: 0;
        font-size: 16px;
        display: flex;
        align-items: center;
        gap: 4px;
    }

    .verification-form-container {
        background-color: var(--bg-primary);
        border: 1px solid var(--border-color);
        border-radius: 12px;
        padding: 24px;
    }

    .verification-form-container h2 {
        margin: 0 0 24px 0;
        font-size: 22px;
        font-weight: 700;
        text-align: center;
    }

    .verification-form {
        margin-bottom: 24px;
    }

    .form-group {
        margin-bottom: 20px;
    }

    .form-group label {
        display: block;
        margin-bottom: 8px;
        font-weight: 600;
        font-size: 16px;
    }

    .form-group small {
        display: block;
        color: var(--text-secondary);
        font-size: 14px;
        margin-top: 5px;
    }

    .secure-info {
        color: #2e7d32;
    }

    .required {
        color: #e0245e;
    }

    textarea {
        width: 100%;
        padding: 12px;
        border: 1px solid var(--border-color);
        border-radius: 8px;
        background-color: var(--bg-primary);
        color: var(--text-primary);
        font-size: 16px;
        font-family: inherit;
        resize: vertical;
        min-height: 100px;
        box-sizing: border-box;
    }

    textarea:focus {
        border-color: var(--accent-color);
        outline: none;
    }

    .file-input-container {
        position: relative;
        margin-bottom: 10px;
    }

    .file-input {
        position: absolute;
        width: 0.1px;
        height: 0.1px;
        opacity: 0;
        overflow: hidden;
        z-index: -1;
    }

    .file-label {
        display: block;
        width: 100%;
        padding: 12px;
        background-color: var(--bg-secondary);
        color: var(--text-secondary);
        border: 1px solid var(--border-color);
        border-radius: 8px;
        cursor: pointer;
        text-overflow: ellipsis;
        white-space: nowrap;
        overflow: hidden;
        text-align: center;
        transition: all 0.2s;
    }

    .file-label:hover {
        background-color: var(--bg-hover);
    }

    .file-preview {
        margin-top: 10px;
        border-radius: 8px;
        overflow: hidden;
        max-width: 200px;
        max-height: 200px;
    }

    .file-preview img {
        width: 100%;
        height: auto;
        object-fit: cover;
    }

    .form-actions {
        display: flex;
        justify-content: center;
        margin-top: 30px;
    }

    .verification-info {
        margin-top: 32px;
        padding-top: 20px;
        border-top: 1px solid var(--border-color);
    }

    .verification-info h3 {
        font-size: 18px;
        margin: 0 0 12px 0;
    }

    .verification-info p {
        color: var(--text-secondary);
        font-size: 15px;
        line-height: 1.5;
    }

    @media (max-width: 768px) {
        .premium-container {
            padding: 16px;
        }

        .verification-form-container,
        .verification-status {
            padding: 16px;
        }

        .status-icon {
            width: 40px;
            height: 40px;
            font-size: 20px;
            margin-right: 16px;
        }

        .status-text h2 {
            font-size: 18px;
        }

        .status-text p {
            font-size: 14px;
        }
    }

    @media (max-width: 480px) {
        .premium-header h1 {
            font-size: 24px;
        }

        .verification-form-container h2 {
            font-size: 20px;
        }

        .benefit-item {
            align-items: center;
        }

        .benefit-text h3 {
            font-size: 16px;
        }

        .benefit-text p {
            font-size: 13px;
        }
    }
</style>