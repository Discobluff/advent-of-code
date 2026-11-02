module Day01 where

part1 :: [Int] -> Int
part1 [] = error "no data"
part1 nums = case [ a * b | a <- nums, b <- nums, a + b == 2020 ] of
    (x:q) -> x
    _ -> error "no output"

part2 :: [Int] -> Int
part2 [] = error "no data"
part2 nums = case [ a * b * c | a <- nums, b <- nums, c <- nums, a + b + c == 2020 ] of
    (x:q) -> x
    _ -> error "no output"