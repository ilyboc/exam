-- Drop tables in correct order (respecting foreign key constraints)
DROP TABLE IF EXISTS ilyes_product_reviews;
DROP TABLE IF EXISTS ilyes_product_images;
DROP TABLE IF EXISTS ilyes_products_tags;
DROP TABLE IF EXISTS ilyes_tags;
DROP TABLE IF EXISTS ilyes_products;
DROP TABLE IF EXISTS ilyes_categories;

-- Create categories table first (no dependencies)
CREATE TABLE ilyes_categories (
    id INT PRIMARY KEY AUTO_INCREMENT,
    slug VARCHAR(100) UNIQUE NOT NULL,
    name VARCHAR(100) NOT NULL,
    url VARCHAR(255)
);

-- Create products table (will reference categories via FK later)
CREATE TABLE ilyes_products (
    id INT PRIMARY KEY AUTO_INCREMENT,
    title VARCHAR(255) NOT NULL,
    description TEXT,
    category_id INT,
    price DECIMAL(10,2),
    discount_percentage DECIMAL(5,2),
    rating DECIMAL(3,2),
    stock INT,
    brand VARCHAR(100),
    sku VARCHAR(50),
    weight DECIMAL(10,2),
    width DECIMAL(10,2),
    height DECIMAL(10,2),
    depth DECIMAL(10,2),
    warranty_information VARCHAR(255),
    shipping_information VARCHAR(255),
    availability_status VARCHAR(50),
    return_policy VARCHAR(255),
    minimum_order_quantity INT,
    created_at TIMESTAMP,
    updated_at TIMESTAMP,
    barcode VARCHAR(50),
    qr_code VARCHAR(255),
    thumbnail VARCHAR(255)
);

-- Create tags table
CREATE TABLE ilyes_tags (
    id INT PRIMARY KEY AUTO_INCREMENT,
    name VARCHAR(100) NOT NULL UNIQUE
);

-- Create products_tags junction table
CREATE TABLE ilyes_products_tags (
    product_id INT,
    tag_id INT,
    PRIMARY KEY (product_id, tag_id)
);

-- Create product_images table
CREATE TABLE ilyes_product_images (
    id INT PRIMARY KEY AUTO_INCREMENT,
    product_id INT,
    image_url VARCHAR(255)
);

-- Create product_reviews table
CREATE TABLE ilyes_product_reviews (
    id INT PRIMARY KEY AUTO_INCREMENT,
    product_id INT,
    rating INT,
    comment TEXT,
    review_date TIMESTAMP,
    reviewer_name VARCHAR(100),
    reviewer_email VARCHAR(100)
);

-- Add foreign key constraints using ALTER TABLE
ALTER TABLE ilyes_products
    ADD CONSTRAINT fk_products_category
    FOREIGN KEY (category_id) REFERENCES ilyes_categories(id);

ALTER TABLE ilyes_products_tags
    ADD CONSTRAINT fk_products_tags_product
    FOREIGN KEY (product_id) REFERENCES ilyes_products(id),
    ADD CONSTRAINT fk_products_tags_tag
    FOREIGN KEY (tag_id) REFERENCES ilyes_tags(id);

ALTER TABLE ilyes_product_images
    ADD CONSTRAINT fk_product_images_product
    FOREIGN KEY (product_id) REFERENCES ilyes_products(id);

ALTER TABLE ilyes_product_reviews
    ADD CONSTRAINT fk_product_reviews_product
    FOREIGN KEY (product_id) REFERENCES ilyes_products(id);