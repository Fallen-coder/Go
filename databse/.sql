-- MySQL Workbench Forward Engineering

SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0;
SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0;
SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION';

-- -----------------------------------------------------
-- Schema Fun_go
-- -----------------------------------------------------
DROP SCHEMA IF EXISTS `Fun_go` ;

-- -----------------------------------------------------
-- Schema Fun_go
-- -----------------------------------------------------
CREATE SCHEMA IF NOT EXISTS `Fun_go` DEFAULT CHARACTER SET utf8 ;
USE `Fun_go` ;

-- -----------------------------------------------------
-- Table `Fun_go`.`users`
-- -----------------------------------------------------
DROP TABLE IF EXISTS `Fun_go`.`users` ;

CREATE TABLE IF NOT EXISTS `Fun_go`.`users` (
  `id` INT NOT NULL,
  `name` VARCHAR(45) NOT NULL,
  `email` VARCHAR(45) NOT NULL,
  `password` VARCHAR(45) NOT NULL,
  `created_at` DATETIME NOT NULL,
  PRIMARY KEY (`id`))
ENGINE = InnoDB;


-- -----------------------------------------------------
-- Table `Fun_go`.`post`
-- -----------------------------------------------------
DROP TABLE IF EXISTS `Fun_go`.`post` ;

CREATE TABLE IF NOT EXISTS `Fun_go`.`posts` (
  `id` INT NOT NULL,
  `users_id` INT NOT NULL,
  `title` VARCHAR(45) NOT NULL,
  `body` TEXT NOT NULL,
  `published_at` DATETIME NOT NULL,
  `deleted_at` DATETIME NULL,
  PRIMARY KEY (`id`),
  INDEX `fk_Post_Users1_idx` (`users_id` ASC) VISIBLE,
  CONSTRAINT `fk_Post_Users1`
    FOREIGN KEY (`users_id`)
    REFERENCES `Fun_go`.`users` (`id`)
    ON DELETE NO ACTION
    ON UPDATE NO ACTION)
ENGINE = InnoDB;


-- -----------------------------------------------------
-- Table `Fun_go`.`comment`
-- -----------------------------------------------------
DROP TABLE IF EXISTS `Fun_go`.`comments` ;

CREATE TABLE IF NOT EXISTS `Fun_go`.`comments` (
  `id` INT NOT NULL,
  `users_id` INT NOT NULL,
  `posts_id` INT NOT NULL,
  `content` VARCHAR(45) NOT NULL,
  `published_at` DATETIME NOT NULL,
  `Deleted_at` DATETIME NULL,
  PRIMARY KEY (`id`),
  INDEX `fk_Comment_Post_idx` (`post_id` ASC) VISIBLE,
  INDEX `fk_Comment_Users1_idx` (`users_id` ASC) VISIBLE,
  CONSTRAINT `fk_Comment_Post`
    FOREIGN KEY (`post_id`)
    REFERENCES `Fun_go`.`post` (`id`)
    ON DELETE NO ACTION
    ON UPDATE NO ACTION,
  CONSTRAINT `fk_Comment_Users1`
    FOREIGN KEY (`users_id`)
    REFERENCES `Fun_go`.`users` (`id`)
    ON DELETE NO ACTION
    ON UPDATE NO ACTION)
ENGINE = InnoDB;


SET SQL_MODE=@OLD_SQL_MODE;
SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS;
SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS;
