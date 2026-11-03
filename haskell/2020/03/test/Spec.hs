module Main where

import Day03 (part1)
import Day03 (part2)
import Parse

import Control.Monad (unless)
import System.Exit (exitFailure)

testExample1 :: IO ()
testExample1 = do
    txt <- readFile "test.txt"
    inputs <- parseIO txt
    let ok = part1 inputs == 7
    putStrLn (if ok then "ok example day03 part1" else "FAIL example day03 part1")
    unless ok exitFailure

testExample2 :: IO ()
testExample2 = do
    txt <- readFile "test.txt"
    inputs <- parseIO txt
    let ok = part2 inputs == 336
    putStrLn (if ok then "ok example  part2" else "FAIL example day03 part2")
    unless ok exitFailure

testInput1 :: IO ()
testInput1 = do
    txt <- readFile "input.txt"
    inputs <- parseIO txt
    let ok = part1 inputs == 230
    putStrLn (if ok then "ok         day03 part1" else "FAIL day03 part1")
    unless ok exitFailure

testInput2 :: IO ()
testInput2 = do
    txt <- readFile "input.txt"
    inputs <- parseIO txt
    let ok = part2 inputs == 9533698720
    putStrLn (if ok then "ok         day03 part2" else "FAIL day03 part2")
    unless ok exitFailure

main :: IO ()
main = do
    testExample1
    testExample2
    testInput1
    testInput2
