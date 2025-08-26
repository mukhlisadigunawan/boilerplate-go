CREATE TABLE incentive_rates (
    rate_code VARCHAR(15) NOT NULL,
    trigger_by VARCHAR(20) NOT NULL,
    calculation_by VARCHAR(20) NOT NULL,
    calculation_type VARCHAR(20) NOT NULL,
    amount DECIMAL(17,2) NOT NULL,
    created_at BIGINT NOT NULL,
    created_by VARCHAR(50) NOT NULL,
    updated_at BIGINT NOT NULL,
    updated_by VARCHAR(50) NOT NULL,
    CONSTRAINT incentive_rates_pk PRIMARY KEY (rate_code),
    INDEX incentive_rates_trigger_by_IDX (trigger_by),
    INDEX incentive_rates_calculation_by_IDX (calculation_by),
    INDEX incentive_rates_calculation_type_IDX (calculation_type),
    INDEX incentive_rates_created_at_IDX (created_at)
);
ENGINE=InnoDB
DEFAULT CHARSET=utf8mb4
COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE incentive_role_types (
	role_type_code varchar(15) NOT NULL,
	role_type varchar(255) NULL,
	rate_code varchar(15) NOT NULL,
	created_at BIGINT NULL,
	created_by varchar(50) NULL,
	updated_at BIGINT NULL,
	updated_by varchar(50) NULL,
	CONSTRAINT incentive_role_types_pk PRIMARY KEY (role_type_code),
	CONSTRAINT incentive_role_types_incentive_rates_FK FOREIGN KEY (rate_code) REFERENCES localdatabase.incentive_rates(rate_code)
)
ENGINE=InnoDB
DEFAULT CHARSET=utf8mb4
COLLATE=utf8mb4_0900_ai_ci;
CREATE INDEX incentive_role_types_role_type_IDX USING BTREE ON localdatabase.incentive_role_types (role_type);
CREATE INDEX incentive_role_types_created_at_IDX USING BTREE ON localdatabase.incentive_role_types (created_at);

CREATE TABLE localdatabase.non_hero_accounts (
	member_code varchar(30) NOT NULL,
	member_name varchar(255) NOT NULL,
	admin_hub_code varchar(30) NOT NULL,
	balance DECIMAL(17,2) NOT NULL,
	bacan INT NOT NULL,
	created_at BIGINT NOT NULL,
	created_by varchar(50) NOT NULL,
	updated_at BIGINT NOT NULL,
	updated_by varchar(50) NOT NULL,
	CONSTRAINT non_hero_accounts_pk PRIMARY KEY (member_code)
)
ENGINE=InnoDB
DEFAULT CHARSET=utf8mb4
COLLATE=utf8mb4_0900_ai_ci;
CREATE INDEX non_hero_accounts_admin_hub_code_IDX USING BTREE ON localdatabase.non_hero_accounts (admin_hub_code);
CREATE INDEX non_hero_accounts_created_at_IDX USING BTREE ON localdatabase.non_hero_accounts (created_at);
CREATE INDEX non_hero_accounts_updated_at_IDX USING BTREE ON localdatabase.non_hero_accounts (updated_at);

CREATE TABLE localdatabase.transactions (
	transaction_code varchar(50) NOT NULL,
	member_code varchar(50) NOT NULL,
	member_name varchar(255) NOT NULL,
	admin_hub_code varchar(30) NOT NULL,
	`role` varchar(30) NOT NULL,
	incentive_role_type varchar(30) NOT NULL,
	transaction_type varchar(20) NOT NULL,
	debit_balance DECIMAL(17,2) NULL,
	credit_balance DECIMAL(17,2) NULL,
	balance DECIMAL(17,2) NULL,
	reference_code varchar(50) NOT NULL,
	description TEXT NULL,
	created_at BIGINT NOT NULL,
	created_by varchar(50) NOT NULL,
	CONSTRAINT transactions_pk PRIMARY KEY (transaction_code)
)
ENGINE=InnoDB
DEFAULT CHARSET=utf8mb4
COLLATE=utf8mb4_0900_ai_ci;
CREATE INDEX transactions_member_code_IDX USING BTREE ON localdatabase.transactions (member_code);
CREATE INDEX transactions_admin_hub_code_IDX USING BTREE ON localdatabase.transactions (admin_hub_code);
CREATE INDEX transactions_role_IDX USING BTREE ON localdatabase.transactions (`role`);
CREATE INDEX transactions_transaction_type_IDX USING BTREE ON localdatabase.transactions (transaction_type);
CREATE INDEX transactions_created_at_IDX USING BTREE ON localdatabase.transactions (created_at);

CREATE TABLE localdatabase.attendence (
	attendence_code varchar(15) NOT NULL,
	member_code varchar(30) NOT NULL,
	member_name varchar(255) NOT NULL,
	admin_hub_code varchar(30) NOT NULL,
	role varchar(50) NULL,
	incentive_role_type varchar(11) NOT NULL,
	rate_code varchar(10) NOT NULL,
	trigger_by varchar(20) NOT NULL,
	calculation_by varchar(20) NOT NULL,
	calculation_type varchar(10) NOT NULL,
	amount DECIMAL(17,2) NULL,
	calculation_amount DECIMAL(17,2) NULL,
	check_in bigint NULL,
	check_out bigint NULL,
	check_in_latitude DECIMAL(9,6) NULL,
	check_in_longitude DECIMAL(10,6) NULL,
	check_out_latitude DECIMAL(9,6) NULL,
	check_out_longitude DECIMAL(10,6) NULL,
	check_in_photo TEXT NULL,
	check_out_photo TEXT NULL,
	created_at BIGINT NULL,
	created_by varchar(50) NULL,
	updated_at TEXT NULL,
	updated_by varchar(50) NULL,
	CONSTRAINT attendence_pk PRIMARY KEY (attendence_code)
)
ENGINE=InnoDB
DEFAULT CHARSET=utf8mb4
COLLATE=utf8mb4_0900_ai_ci;
-- 
CREATE INDEX attendence_member_code_IDX USING BTREE ON localdatabase.attendence (member_code);
CREATE INDEX attendence_member_name_IDX USING BTREE ON localdatabase.attendence (member_name);
CREATE INDEX attendence_admin_hub_code_IDX USING BTREE ON localdatabase.attendence (admin_hub_code);
CREATE INDEX attendence_incentive_role_type_IDX USING BTREE ON localdatabase.attendence (incentive_role_type);
CREATE INDEX attendence_rate_code_IDX USING BTREE ON localdatabase.attendence (rate_code);
CREATE INDEX attendence_trigger_by_IDX USING BTREE ON localdatabase.attendence (trigger_by);
CREATE INDEX attendence_calculation_by_IDX USING BTREE ON localdatabase.attendence (calculation_by);
CREATE INDEX attendence_calculation_type_IDX USING BTREE ON localdatabase.attendence (calculation_type);
CREATE INDEX attendence_check_in_IDX USING BTREE ON localdatabase.attendence (check_in);
CREATE INDEX attendence_check_out_IDX USING BTREE ON localdatabase.attendence (check_out);
CREATE INDEX attendence_created_at_IDX USING BTREE ON localdatabase.attendence (created_at);

--=====================================================================================================

CREATE TABLE attendances (
    attendance_code VARCHAR(20) PRIMARY KEY, -- AC.DDMMYYYYSSSNNNN
    member_code VARCHAR(30),
    member_name TEXT,
    admin_hub VARCHAR(30),
    role VARCHAR(50),
    incentive_role_type VARCHAR(11),
    rate_code VARCHAR(10),
    check_in TIMESTAMP,
    check_out TIMESTAMP,
    check_in_latitude DECIMAL(9,6),
    check_in_longitude DECIMAL(10,6),
    check_out_latitude DECIMAL(9,6),
    check_out_longitude DECIMAL(10,6),
    check_in_photo TEXT,
    check_out_photo TEXT,
    created_at TIMESTAMP,
    created_by VARCHAR(50),
    updated_at TIMESTAMP,
    updated_by VARCHAR(50),

    -- Indexes
    INDEX idx_member_code (member_code),
    INDEX idx_member_name (member_name(255)), -- for TEXT field
    INDEX idx_admin_hub (admin_hub),
    INDEX idx_check_in (check_in),
    INDEX idx_check_out (check_out),
    INDEX idx_created_at (created_at),

    -- Foreign Keys
    CONSTRAINT fk_incentive_role_type FOREIGN KEY (incentive_role_type)
        REFERENCES incentive_role_types(role_type_code),
    CONSTRAINT fk_rate_code_att FOREIGN KEY (rate_code)
        REFERENCES incentive_rates(rate_code)
);


