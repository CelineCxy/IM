# 商品表，记录商品信息、库存和单价
CREATE TABLE products (
    id BIGINT NOT NULL AUTO_INCREMENT,  # 商品 ID，自动生成
    name VARCHAR(100) NOT NULL,         # 商品名称
    stock INT UNSIGNED NOT NULL,       # 当前库存件数
    price_cents BIGINT NOT NULL,        # 每件商品的价格，单位为分，19900 表示 199 元

    PRIMARY KEY (id)                  
) ENGINE=InnoDB;                      

# 订单表，本示例中一条订单只包含一种商品
CREATE TABLE orders (
    id BIGINT NOT NULL AUTO_INCREMENT,  # 订单 ID，自动生成
    user_id BIGINT NOT NULL,            # 下单用户的 ID
    product_id BIGINT NOT NULL,         # 购买的商品 ID
    quantity INT UNSIGNED NOT NULL,    # 购买件数，业务代码需保证大于 0
    amount_cents BIGINT NOT NULL,       # 下单时的订单总金额，单位为分，等于当时单价乘以件数
    status VARCHAR(20) NOT NULL DEFAULT 'pending',  # 订单状态，默认 pending 表示待处理
    created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6), 

    PRIMARY KEY (id),                  

    KEY idx_orders_user_id (user_id),   

    CONSTRAINT fk_orders_user          
        FOREIGN KEY (user_id) REFERENCES user (id),  

    CONSTRAINT fk_orders_product      
        FOREIGN KEY (product_id) REFERENCES products (id) 
) ENGINE=InnoDB;

# 支付记录表，创建记录本身不会发生实际扣款
CREATE TABLE payments (
    id BIGINT NOT NULL AUTO_INCREMENT, 
    order_id BIGINT NOT NULL,           # 此支付记录所属的订单 ID
    amount_cents BIGINT NOT NULL,       # 本次支付记录的金额，单位为分，本示例与订单总金额一致
    status VARCHAR(20) NOT NULL DEFAULT 'pending',  # 支付状态，默认 pending 表示待支付
    created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    PRIMARY KEY (id),                  

    UNIQUE KEY uk_payments_order_id (order_id),  

    CONSTRAINT fk_payments_order     
        FOREIGN KEY (order_id) REFERENCES orders (id)
) ENGINE=InnoDB;

