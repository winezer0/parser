// SPDX-License-Identifier: MIT
pragma solidity ^0.8.0;
import "./other.sol";

contract Counter {
    uint256 private count;

    event CountChanged(uint256 newCount);

    constructor() {
        count = 0;
    }

    function increment() public {
        count += 1;
        emit CountChanged(count);
    }

    function getCount() public view returns (uint256) {
        return count;
    }
}
