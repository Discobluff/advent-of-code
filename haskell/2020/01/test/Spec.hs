module Main where

import Control.Monad (unless)
import System.Exit (exitFailure)
import Day01 (part1)
import Day01 (part2)

testExample1 :: IO ()
testExample1 = do
    nums <- map read . lines <$> readFile "test.txt"
    let ok = part1 nums == 514579
    putStrLn (if ok then "ok example day01 part1" else "FAIL example day01 part1")
    unless ok exitFailure

testExample2 :: IO ()
testExample2 = do
    nums <- map read . lines <$> readFile "test.txt"
    let ok = part2 nums == 241861950
    putStrLn (if ok then "ok example day01 part2" else "FAIL example day01 part2")
    unless ok exitFailure

testInput1 :: IO ()
testInput1 = do
    nums <- map read . lines <$> readFile "input.txt"
    let ok = part1 nums == 955584
    putStrLn (if ok then "ok         day01 part1" else "FAIL day01 part1")
    unless ok exitFailure

testInput2 :: IO ()
testInput2 = do
    nums <- map read . lines <$> readFile "input.txt"
    let ok = part2 nums == 287503934
    putStrLn (if ok then "ok         day01 part2" else "FAIL day01 part2")
    unless ok exitFailure

main :: IO ()
main = do
    testExample1
    testExample2
    testInput1
    testInput2
