import { API } from "../services/API.js";

const template = document.createElement('template');
template.innerHTML = `
    <dialog id="add-product-dialog">
        <button class="close-btn" id="close-dialog">&times;</button>
        <h3>Add New Product</h3>
        <form id="product-form">
            <div class="form-group">
                <label for="product-name">Product Name *</label>
                <input type="text" id="product-name" name="name" required>
            </div>

            <div class="form-group">
                <label for="product-price">Price *</label>
                <input type="number" id="product-price" name="price" step="0.01" min="0" required>
            </div>

            <div class="form-group">
                <label for="product-description">Description</label>
                <textarea id="product-description" name="description" rows="4"></textarea>
            </div>

            <div class="form-group">
                <label for="product-image">Product Images</label>
                <div id="images-container" class="images-container">
                    <div id="drop-zone" class="drop-zone">
                        <span class="upload-icon">+</span>
                        <input type="file" id="product-image" name="image" accept="image/*" multiple style="display: none;">
                    </div>
                </div>
                <p class="drop-zone-hint">Click to upload or drag and drop (multiple images supported)</p>
                <input type="hidden" id="images-data" name="imagesData">
            </div>

            <div class="form-group">
                <label for="product-category">Category</label>
                <select id="product-category" name="category">
                    <option value="">Select a category...</option>
                </select>
            </div>

            <div class="form-group">
                <label for="product-rating">Rating</label>
                <input type="number" id="product-rating" name="rating" step="0.1" min="0" max="5">
            </div>

            <div id="form-message"></div>

            <div id="upload-progress" class="upload-progress" style="display: none;">
                <div class="progress-info">
                    <span id="progress-text">Uploading...</span>
                    <span id="progress-percentage">0%</span>
                </div>
                <div class="progress-bar-container">
                    <div id="progress-bar-fill" class="progress-bar-fill"></div>
                </div>
            </div>

            <div class="form-actions">
                <button type="submit" class="action-btn" id="submit-btn">Create Product</button>
                <button type="button" class="cancel-btn" id="cancel-btn">Cancel</button>
            </div>
        </form>
    </dialog>

    <style>
        .form-group {
            margin-bottom: 1rem;
        }

        .form-group label {
            display: block;
            margin-bottom: 0.5rem;
            color: var(--textColor);
            font-weight: 500;
        }

        .form-group input,
        .form-group textarea,
        .form-group select {
            width: 100%;
            padding: 0.5rem;
            border: 1px solid var(--secondaryColor);
            border-radius: 5px;
            background-color: var(--background-surface);
            color: var(--textColor);
            font-size: 1rem;
        }

        .form-group textarea {
            resize: vertical;
            font-family: inherit;
        }

        .form-group input:focus,
        .form-group textarea:focus,
        .form-group select:focus {
            outline: none;
            border-color: var(--highlightColor);
        }

        .form-actions {
            display: flex;
            gap: 1rem;
            justify-content: flex-end;
            margin-top: 1.5rem;
        }

        #form-message {
            margin: 1rem 0;
            padding: 0.75rem;
            border-radius: 5px;
            display: none;
        }

        #form-message.success {
            display: block;
            background-color: rgba(10, 193, 137, 0.2);
            border: 1px solid var(--color6);
            color: var(--color6);
        }

        #form-message.error {
            display: block;
            background-color: rgba(255, 0, 0, 0.2);
            border: 1px solid #ff4444;
            color: #ff6666;
        }

        #submit-btn:disabled {
            opacity: 0.5;
            cursor: not-allowed;
        }

        .upload-progress {
            margin: 1rem 0;
            padding: 1rem;
            background-color: var(--background-surface);
            border: 1px solid var(--borderColor);
            border-radius: 8px;
        }

        .progress-info {
            display: flex;
            justify-content: space-between;
            align-items: center;
            margin-bottom: 0.5rem;
            font-size: 0.9rem;
        }

        #progress-text {
            color: var(--textColor);
            font-weight: 500;
        }

        #progress-percentage {
            color: var(--highlightColor);
            font-weight: 600;
        }

        .progress-bar-container {
            width: 100%;
            height: 8px;
            background-color: var(--lightGray);
            border-radius: 4px;
            overflow: hidden;
        }

        .progress-bar-fill {
            height: 100%;
            background: linear-gradient(90deg, var(--highlightColor), var(--color5));
            border-radius: 4px;
            transition: width 0.3s ease;
            width: 0%;
        }

        .images-container {
            display: flex;
            flex-wrap: wrap;
            gap: 1rem;
        }

        .drop-zone {
            border: 2px dashed var(--borderColor);
            border-radius: 8px;
            text-align: center;
            background-color: var(--background-surface);
            transition: all 0.2s ease;
            position: relative;
            width: 120px;
            height: 120px;
            display: flex;
            align-items: center;
            justify-content: center;
            cursor: pointer;
            flex-shrink: 0;
        }

        .drop-zone:hover {
            border-color: var(--highlightColor);
            background-color: var(--primaryColor);
        }

        .drop-zone.drag-over {
            border-color: var(--highlightColor);
            background-color: var(--highlight2);
            border-width: 3px;
        }

        .upload-icon {
            font-size: 3rem;
            color: var(--borderColor);
            line-height: 1;
            font-weight: 300;
        }

        .drop-zone:hover .upload-icon {
            color: var(--highlightColor);
        }

        .drop-zone-hint {
            margin: 0.5rem 0 0 0;
            font-size: 0.875rem;
            color: var(--secondaryColor);
        }

        .image-item {
            position: relative;
            width: 120px;
            height: 120px;
            border-radius: 8px;
            overflow: hidden;
            border: 2px solid var(--borderColor);
            flex-shrink: 0;
        }

        .image-item img {
            width: 100%;
            height: 100%;
            object-fit: cover;
        }

        .remove-image-btn {
            position: absolute;
            top: 5px;
            right: 5px;
            width: 24px;
            height: 24px;
            background-color: rgba(255, 68, 68, 0.9);
            color: var(--white);
            border: none;
            border-radius: 50%;
            cursor: pointer;
            font-size: 1rem;
            line-height: 1;
            display: flex;
            align-items: center;
            justify-content: center;
            padding: 0;
            margin: 0;
            transition: all 0.2s ease;
            box-shadow: 0 2px 4px rgba(0, 0, 0, 0.2);
        }

        .remove-image-btn:hover {
            background-color: rgba(204, 0, 0, 0.9);
            transform: scale(1.1);
        }
    </style>
`;

export class AddProductForm extends HTMLElement {
    constructor() {
        super();
        this.dialog = null;
        this.form = null;
        this.categories = [];
        this.uploadedImages = [];
    }

    async loadCategories() {
        try {
            const categories = await API.getCategories();
            if (categories && categories.length > 0) {
                this.categories = categories;
                const categorySelect = this.querySelector('#product-category');
                if (categorySelect) {
                    // Clear existing options except the first one
                    categorySelect.innerHTML = '<option value="">Select a category...</option>';

                    // Add category options
                    categories.forEach(category => {
                        const option = document.createElement('option');
                        option.value = category.id || category.name;
                        option.textContent = category.name;
                        categorySelect.appendChild(option);
                    });
                }
            }
        } catch (error) {
            console.error('Failed to load categories:', error);
        }
    }

    showMessage(message, type = 'success') {
        const messageEl = this.querySelector('#form-message');
        if (messageEl) {
            messageEl.textContent = message;
            messageEl.className = type;
        }
    }

    hideMessage() {
        const messageEl = this.querySelector('#form-message');
        if (messageEl) {
            messageEl.style.display = 'none';
            messageEl.className = '';
        }
    }

    resetForm() {
        if (this.form) {
            this.form.reset();
        }
        this.hideMessage();
        this.clearAllImages();
    }

    handleImageFiles(files) {
        const validFiles = Array.from(files).filter(file => file.type.startsWith('image/'));
        if (validFiles.length === 0) {
            this.showMessage('Please select valid image files', 'error');
            return;
        }

        validFiles.forEach(file => {
            const reader = new FileReader();
            reader.onload = (e) => {
                this.addImagePreview(e.target.result);
            };
            reader.readAsDataURL(file);
        });
    }

    addImagePreview(imageData) {
        // Add to uploaded images array
        this.uploadedImages.push(imageData);

        // Update hidden input
        this.updateImagesData();

        // Create image preview element
        const container = this.querySelector('#images-container');
        const dropZone = this.querySelector('#drop-zone');

        if (!container) return;

        const imageItem = document.createElement('div');
        imageItem.className = 'image-item';
        imageItem.dataset.index = this.uploadedImages.length - 1;

        imageItem.innerHTML = `
            <img src="${imageData}" alt="Product image">
            <button type="button" class="remove-image-btn" data-index="${this.uploadedImages.length - 1}">&times;</button>
        `;

        // Add event listener to remove button
        const removeBtn = imageItem.querySelector('.remove-image-btn');
        removeBtn.addEventListener('click', (e) => {
            e.stopPropagation();
            this.removeImage(parseInt(e.target.dataset.index));
        });

        // Insert before drop zone
        container.insertBefore(imageItem, dropZone);
    }

    removeImage(index) {
        // Remove from array
        this.uploadedImages.splice(index, 1);

        // Update hidden input
        this.updateImagesData();

        // Re-render all images
        this.renderImages();
    }

    renderImages() {
        const container = this.querySelector('#images-container');
        const dropZone = this.querySelector('#drop-zone');

        if (!container) return;

        // Remove all image items
        const imageItems = container.querySelectorAll('.image-item');
        imageItems.forEach(item => item.remove());

        // Re-add all images
        this.uploadedImages.forEach((imageData, index) => {
            const imageItem = document.createElement('div');
            imageItem.className = 'image-item';
            imageItem.dataset.index = index;

            imageItem.innerHTML = `
                <img src="${imageData}" alt="Product image">
                <button type="button" class="remove-image-btn" data-index="${index}">&times;</button>
            `;

            const removeBtn = imageItem.querySelector('.remove-image-btn');
            removeBtn.addEventListener('click', (e) => {
                e.stopPropagation();
                this.removeImage(parseInt(e.target.dataset.index));
            });

            container.insertBefore(imageItem, dropZone);
        });
    }

    updateImagesData() {
        const imagesDataInput = this.querySelector('#images-data');
        if (imagesDataInput) {
            imagesDataInput.value = JSON.stringify(this.uploadedImages);
        }
    }

    clearAllImages() {
        this.uploadedImages = [];
        const fileInput = this.querySelector('#product-image');
        const imagesDataInput = this.querySelector('#images-data');

        if (fileInput) {
            fileInput.value = '';
        }
        if (imagesDataInput) {
            imagesDataInput.value = '';
        }

        // Remove all image previews
        this.renderImages();
    }

    setupImageUpload() {
        const dropZone = this.querySelector('#drop-zone');
        const fileInput = this.querySelector('#product-image');
        const container = this.querySelector('#images-container');

        if (!dropZone || !fileInput || !container) return;

        // Click drop zone to open file selector
        dropZone.addEventListener('click', (e) => {
            e.stopPropagation();
            fileInput.click();
        });

        // Prevent default drag behaviors on container
        ['dragenter', 'dragover', 'dragleave', 'drop'].forEach(eventName => {
            container.addEventListener(eventName, (e) => {
                e.preventDefault();
                e.stopPropagation();
            });
        });

        // Highlight drop zone when item is dragged over container
        ['dragenter', 'dragover'].forEach(eventName => {
            container.addEventListener(eventName, () => {
                dropZone.classList.add('drag-over');
            });
        });

        ['dragleave', 'drop'].forEach(eventName => {
            container.addEventListener(eventName, () => {
                dropZone.classList.remove('drag-over');
            });
        });

        // Handle dropped files
        container.addEventListener('drop', (e) => {
            e.preventDefault();
            const files = e.dataTransfer.files;
            if (files.length > 0) {
                this.handleImageFiles(files);
            }
        });

        // Handle file input change
        fileInput.addEventListener('change', (e) => {
            e.preventDefault();
            console.log(e.target.files);
            if (e.target.files.length > 0) {
                this.handleImageFiles(e.target.files);
            }
        });
    }

    async handleSubmit(event) {
        event.preventDefault();

        const submitBtn = this.querySelector('#submit-btn');
        const formData = new FormData(this.form);

        // Build product data object
        const productData = {
            name: formData.get('name'),
            description: formData.get('description') || '',
            price: parseFloat(formData.get('price')),
            images: this.uploadedImages.length > 0 ? this.uploadedImages : [],
            category: formData.get('category') || '',
            rating: formData.get('rating') ? parseFloat(formData.get('rating')) : 0
        };

        // Disable submit button
        submitBtn.disabled = true;
        submitBtn.textContent = 'Creating...';

        try {
            // Use fetch with SSE streaming
            const formPayload = new FormData();
            formPayload.append('name', productData.name);
            formPayload.append('description', productData.description);
            formPayload.append('price', productData.price);
            formPayload.append('category', productData.category);
            formPayload.append('rating', productData.rating);

            // Append images as blobs (base64 to Blob)
            this.uploadedImages.forEach((imgData, idx) => {
                // Convert base64 to Blob
                const arr = imgData.split(',');
                const mime = arr[0].match(/:(.*?);/)[1];
                const bstr = atob(arr[1]);
                let n = bstr.length;
                const u8arr = new Uint8Array(n);
                while (n--) {
                    u8arr[n] = bstr.charCodeAt(n);
                }
                const blob = new Blob([u8arr], { type: mime });
                formPayload.append('images', blob, `image${idx}.png`);
            });

            const response = await fetch('/api/products/create/', {
                method: 'POST',
                body: formPayload,
                // Don't set Content-Type header - browser will set it automatically with boundary
                headers: {
                    'Accept': 'text/event-stream'
                }
            });

            if (!response.ok) {
                throw new Error('Failed to create product');
            }

            // Read the response as a stream
            const reader = response.body.getReader();
            const decoder = new TextDecoder();
            let buffer = '';

            while (true) {
                const { done, value } = await reader.read();
                if (done) break;

                buffer += decoder.decode(value, { stream: true });
                const lines = buffer.split('\n\n');
                buffer = lines.pop() || '';

                for (const line of lines) {
                    if (line.startsWith('event:')) {
                        const eventMatch = line.match(/event: (.+)\ndata: (.+)/s);
                        if (eventMatch) {
                            const eventType = eventMatch[1];
                            const data = JSON.parse(eventMatch[2]);

                            this.handleSSEEvent(eventType, data, submitBtn);
                        }
                    }
                }
            }

        } catch (error) {
            console.error('Error creating product:', error);
            this.showMessage('An error occurred. Please try again.', 'error');
            submitBtn.disabled = false;
            submitBtn.textContent = 'Create Product';
        }
    }

    handleSSEEvent(eventType, data, submitBtn) {
        const progressContainer = this.querySelector('#upload-progress');
        const progressText = this.querySelector('#progress-text');
        const progressPercentage = this.querySelector('#progress-percentage');
        const progressBarFill = this.querySelector('#progress-bar-fill');

        switch (eventType) {
            case 'progress':
                if (data.step === 'uploading_image') {
                    // Show progress bar when starting image upload
                    if (progressContainer) progressContainer.style.display = 'block';

                    const percentage = Math.round((data.index / data.total) * 100);
                    if (progressText) progressText.textContent = data.message;
                    if (progressPercentage) progressPercentage.textContent = `${percentage}%`;
                    if (progressBarFill) progressBarFill.style.width = `${percentage}%`;
                } else {
                    if (progressText) progressText.textContent = data.message || 'Processing...';
                }
                submitBtn.textContent = data.message || 'Processing...';
                console.log('Progress:', data);
                break;

            case 'image_uploaded':
                // Update progress bar
                const uploadedPercentage = Math.round(((data.index + 1) / data.total) * 100);
                if (progressText) progressText.textContent = `Uploaded ${data.index + 1} of ${data.total} images`;
                if (progressPercentage) progressPercentage.textContent = `${uploadedPercentage}%`;
                if (progressBarFill) progressBarFill.style.width = `${uploadedPercentage}%`;

                submitBtn.textContent = `Uploaded ${data.index + 1}/${data.total} images`;
                console.log('Image uploaded:', data.image_url);
                break;

            case 'image_upload_error':
                console.error('Image upload error:', data);
                // Don't hide progress, just log the error
                break;

            case 'complete':
                // Complete the progress bar
                if (progressBarFill) progressBarFill.style.width = '100%';
                if (progressPercentage) progressPercentage.textContent = '100%';
                if (progressText) progressText.textContent = 'Upload complete!';

                this.showMessage('Product created successfully!', 'success');
                submitBtn.textContent = 'Create Product';
                submitBtn.disabled = false;

                // Hide progress bar and reset form after a short delay
                setTimeout(() => {
                    if (progressContainer) progressContainer.style.display = 'none';
                    if (progressBarFill) progressBarFill.style.width = '0%';

                    this.resetForm();
                    this.close();

                    // Dispatch custom event to notify parent components
                    this.dispatchEvent(new CustomEvent('product-created', {
                        detail: { product: data },
                        bubbles: true,
                        composed: true
                    }));
                }, 1500);
                break;

            case 'error':
                // Hide progress bar on error
                if (progressContainer) progressContainer.style.display = 'none';
                if (progressBarFill) progressBarFill.style.width = '0%';

                this.showMessage(data.error || 'Failed to create product', 'error');
                submitBtn.disabled = false;
                submitBtn.textContent = 'Create Product';
                break;
        }
    }

    open() {
        if (this.dialog) {
            document.body.style.overflow = 'hidden';
            this.dialog.showModal();
            // Load categories when opening
            this.loadCategories();
        }
    }

    close() {
        if (this.dialog) {
            document.body.style.overflow = '';
            this.dialog.close();
            this.resetForm();
        }
    }

    connectedCallback() {
        this.appendChild(template.content.cloneNode(true));

        this.dialog = this.querySelector('#add-product-dialog');
        this.form = this.querySelector('#product-form');

        // Setup image upload functionality
        this.setupImageUpload();

        // Handle form submission
        this.form.addEventListener('submit', this.handleSubmit.bind(this));

        // Handle close button
        const closeBtn = this.querySelector('#close-dialog');
        if (closeBtn) {
            closeBtn.addEventListener('click', () => this.close());
        }

        // Handle cancel button
        const cancelBtn = this.querySelector('#cancel-btn');
        if (cancelBtn) {
            cancelBtn.addEventListener('click', () => this.close());
        }

        // Handle ESC key
        this.dialog.addEventListener('cancel', () => {
            this.resetForm();
        });
    }

    disconnectedCallback() {
        // Clean up event listeners if needed
        if (this.form) {
            this.form.removeEventListener('submit', this.handleSubmit);
        }
    }
}

customElements.define('add-product-form', AddProductForm);
